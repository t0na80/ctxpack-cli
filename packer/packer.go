// Package packer turns a directory of text snippets into a token-bounded
// context block suitable for pasting into a model prompt.
package packer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Errors returned by Pack and LoadDir.
var (
	ErrEmptyBudget = errors.New("packer: budget must be greater than zero")
	ErrNoSnippets  = errors.New("packer: no snippets fit the budget")
)

// charsPerToken is the rough ratio used by EstimateTokens.
const charsPerToken = 4

// Snippet is one candidate fragment read from disk.
type Snippet struct {
	Path   string
	Text   string
	Score  float64
	Tokens int
}

// Result describes the outcome of a packing pass.
type Result struct {
	Selected []Snippet
	Skipped  []Snippet
	Used     int
	Budget   int
}

var textExtensions = map[string]bool{
	".md": true, ".txt": true, ".go": true,
	".json": true, ".yaml": true, ".yml": true,
}

// EstimateTokens approximates the token count of text at four characters per
// token, with a floor of one for any non-empty input.
func EstimateTokens(text string) int {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return 0
	}
	tokens := len(trimmed) / charsPerToken
	if tokens < 1 {
		tokens = 1
	}
	return tokens
}

// Score counts case-insensitive term hits. With no terms every snippet scores
// 1 so that ranking falls back to token density alone.
func Score(text string, terms []string) float64 {
	if len(terms) == 0 {
		return 1
	}
	lower := strings.ToLower(text)
	var score float64
	for _, term := range terms {
		term = strings.ToLower(strings.TrimSpace(term))
		if term == "" {
			continue
		}
		score += float64(strings.Count(lower, term))
	}
	return score
}

// LoadDir walks root and reads every file with a text extension. Hidden
// directories are skipped; symlinked files are followed.
func LoadDir(root string, terms []string) ([]Snippet, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("packer: %s is not a directory", root)
	}
	var snippets []Snippet
	err = filepath.Walk(root, func(path string, fi os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if fi.IsDir() {
			if path != root && strings.HasPrefix(fi.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !textExtensions[strings.ToLower(filepath.Ext(path))] {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			rel = path
		}
		text := string(raw)
		snippets = append(snippets, Snippet{
			Path:   filepath.ToSlash(rel),
			Text:   text,
			Score:  Score(text, terms),
			Tokens: EstimateTokens(text),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return snippets, nil
}

// Pack selects snippets greedily by score per token until the budget is spent.
// Snippets that do not fit are reported in Skipped rather than dropped.
func Pack(snippets []Snippet, budget int) (Result, error) {
	if budget <= 0 {
		return Result{}, ErrEmptyBudget
	}
	ranked := make([]Snippet, len(snippets))
	copy(ranked, snippets)
	sort.SliceStable(ranked, func(i, j int) bool {
		di, dj := density(ranked[i]), density(ranked[j])
		if di != dj {
			return di > dj
		}
		return ranked[i].Path < ranked[j].Path
	})
	res := Result{Budget: budget}
	for _, snippet := range ranked {
		if snippet.Tokens == 0 {
			continue
		}
		if res.Used+snippet.Tokens > budget {
			res.Skipped = append(res.Skipped, snippet)
			continue
		}
		res.Selected = append(res.Selected, snippet)
		res.Used += snippet.Tokens
	}
	if len(res.Selected) == 0 {
		return res, ErrNoSnippets
	}
	return res, nil
}

func density(s Snippet) float64 {
	if s.Tokens == 0 {
		return 0
	}
	return s.Score / float64(s.Tokens)
}

// Render formats a result as a markdown block or a plain text transcript.
func Render(res Result, format string) string {
	var b strings.Builder
	if format == "plain" {
		for _, s := range res.Selected {
			fmt.Fprintf(&b, "== %s ==\n%s\n\n", s.Path, strings.TrimRight(s.Text, "\n"))
		}
		return b.String()
	}
	fmt.Fprintf(&b, "<!-- context block: %d/%d tokens, %d snippets -->\n\n", res.Used, res.Budget, len(res.Selected))
	for _, s := range res.Selected {
		fmt.Fprintf(&b, "## %s (%d tokens)\n\n```\n%s\n```\n\n", s.Path, s.Tokens, strings.TrimRight(s.Text, "\n"))
	}
	return b.String()
}
