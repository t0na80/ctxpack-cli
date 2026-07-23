package packer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEstimateTokens(t *testing.T) {
	cases := []struct {
		name string
		text string
		want int
	}{
		{"empty", "   \n\t", 0},
		{"short", "hi", 1},
		{"exact", "abcdefgh", 2},
		{"long", strings.Repeat("x", 400), 100},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := EstimateTokens(tc.text); got != tc.want {
				t.Fatalf("EstimateTokens() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestScoreCountsTermHits(t *testing.T) {
	text := "cron retry cron backoff"
	if got := Score(text, []string{"cron"}); got != 2 {
		t.Fatalf("Score = %v, want 2", got)
	}
	if got := Score(text, nil); got != 1 {
		t.Fatalf("Score without terms = %v, want 1", got)
	}
}

func TestPackRespectsBudget(t *testing.T) {
	snippets := []Snippet{
		{Path: "a.md", Text: strings.Repeat("a", 400), Score: 4, Tokens: 100},
		{Path: "b.md", Text: strings.Repeat("b", 800), Score: 8, Tokens: 200},
		{Path: "c.md", Text: strings.Repeat("c", 200), Score: 1, Tokens: 50},
	}
	res, err := Pack(snippets, 160)
	if err != nil {
		t.Fatalf("Pack returned error: %v", err)
	}
	if res.Used > res.Budget {
		t.Fatalf("used %d exceeds budget %d", res.Used, res.Budget)
	}
	if len(res.Selected) != 2 || res.Selected[0].Path != "a.md" || res.Selected[1].Path != "c.md" {
		t.Fatalf("unexpected selection: %+v", res.Selected)
	}
	if len(res.Skipped) != 1 || res.Skipped[0].Path != "b.md" {
		t.Fatalf("unexpected skipped set: %+v", res.Skipped)
	}
}

func TestPackRejectsEmptyBudget(t *testing.T) {
	if _, err := Pack(nil, 0); err != ErrEmptyBudget {
		t.Fatalf("err = %v, want ErrEmptyBudget", err)
	}
}

func TestLoadDirFiltersExtensions(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"keep.md":        "# note\ncron retry\n",
		"drop.bin":       "\x00\x01binary",
		"nested/also.go": "package nested\n",
	}
	for name, body := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	snippets, err := LoadDir(root, []string{"cron"})
	if err != nil {
		t.Fatalf("LoadDir error: %v", err)
	}
	if len(snippets) != 2 {
		t.Fatalf("got %d snippets, want 2", len(snippets))
	}
	if snippets[0].Path != "keep.md" || snippets[0].Score != 1 {
		t.Fatalf("unexpected first snippet: %+v", snippets[0])
	}
}

func TestRenderMarkdownHeader(t *testing.T) {
	res := Result{Selected: []Snippet{{Path: "a.md", Text: "cron\n", Tokens: 1}}, Used: 1, Budget: 8}
	out := Render(res, "markdown")
	for _, want := range []string{"1/8 tokens", "## a.md", "```"} {
		if !strings.Contains(out, want) {
			t.Fatalf("render output missing %q: %s", want, out)
		}
	}
	if plain := Render(res, "plain"); !strings.Contains(plain, "== a.md ==") {
		t.Fatalf("plain render missing header: %s", plain)
	}
}
