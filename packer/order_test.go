package packer

import "testing"

func TestPackBreaksDensityTiesByPath(t *testing.T) {
	snippets := []Snippet{
		{Path: "z.md", Text: "zz", Score: 1, Tokens: 10},
		{Path: "a.md", Text: "aa", Score: 1, Tokens: 10},
	}
	res, err := Pack(snippets, 20)
	if err != nil {
		t.Fatalf("Pack error: %v", err)
	}
	if len(res.Selected) != 2 {
		t.Fatalf("expected both snippets, got %d", len(res.Selected))
	}
	if res.Selected[0].Path != "a.md" {
		t.Fatalf("first selected = %q, want a.md", res.Selected[0].Path)
	}
}
