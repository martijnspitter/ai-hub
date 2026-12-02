package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestRenderMarkdown(t *testing.T) {
	body := strings.Join([]string{
		"# Plan",
		"Run **make check** and *then* `make e2e`, see [the roadmap](https://example.test/roadmap).",
		"- first",
		"  - nested",
		"2. numbered",
		"> quoted",
		"```",
		"go test ./...   # keeps   spacing",
		"```",
		"snake_case_name stays, @anna/agent too",
	}, "\n")
	got := renderMarkdown(body, 100)
	want := []string{
		"Plan",
		"Run make check and then make e2e, see the roadmap (https://example.test/roadmap).",
		"• first",
		"  • nested",
		"2. numbered",
		"▏ quoted",
		"│ go test ./...   # keeps   spacing",
		"snake_case_name stays, @anna/agent too",
	}
	plain := make([]string, len(got))
	for i, l := range got {
		plain[i] = ansi.Strip(l)
	}
	if strings.Join(plain, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(plain, "\n"), strings.Join(want, "\n"))
	}
	if got[1] == plain[1] {
		t.Fatal("bold, italic, code and links are styled")
	}
}

func TestRenderMarkdownLabelsDiagramsAndCharts(t *testing.T) {
	body := strings.Join([]string{
		"```mermaid",
		"sequenceDiagram",
		"```",
		"```vega-lite",
		`{"mark": "bar"}`,
		"```",
		"```go",
		"x := 1",
		"```",
	}, "\n")
	want := []string{
		"diagram (open in web)",
		"│ sequenceDiagram",
		"chart (open in web)",
		`│ {"mark": "bar"}`,
		"│ x := 1",
	}
	got := renderMarkdown(body, 80)
	for i := range got {
		got[i] = ansi.Strip(got[i])
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestRenderMarkdownWrapsWithoutSpillingStyles(t *testing.T) {
	got := renderMarkdown("- **a bold claim that wraps** over lines", 14)
	for i, l := range got {
		if w := ansi.StringWidth(l); w > 14 {
			t.Errorf("line %d is %d wide: %q", i, w, l)
		}
		if strings.Count(l, "\x1b[1m") != strings.Count(l, "\x1b[m")+strings.Count(l, "\x1b[0m") && strings.Contains(l, "\x1b[1m") {
			t.Errorf("line %d leaves a style open: %q", i, l)
		}
	}
	if plain := ansi.Strip(got[1]); !strings.HasPrefix(plain, "  ") {
		t.Fatalf("list items wrap under their text: %q", plain)
	}
}

func TestRenderMarkdownIsEscapeSafe(t *testing.T) {
	for _, l := range renderMarkdown("**\x1b[2Jbold** `\x1b]0;title\x07` [x](\x1b[31mhttp://e.test)", 80) {
		if strings.Contains(l, "\x1b[2J") || strings.Contains(l, "\x1b]0;") || strings.Contains(l, "\x1b[31m") {
			t.Fatalf("escape sequences from the message reach the terminal: %q", l)
		}
	}
}

func TestRenderMarkdownKeepsPunctuationWithItsWord(t *testing.T) {
	got := renderMarkdown("see **the roadmap**.", 12)
	if plain := ansi.Strip(got[len(got)-1]); plain != "roadmap." {
		t.Fatalf("got %q", got)
	}
}
