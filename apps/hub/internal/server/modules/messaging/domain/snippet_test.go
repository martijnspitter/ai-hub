package domain_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/domain"
)

func TestSnippet(t *testing.T) {
	long := strings.Repeat("lorem ipsum dolor sit amet ", 20)
	cases := []struct {
		name, body string
		terms      []string
		want       string
	}{
		{"short body, marked", "We decided on the migration plan.", []string{"migration"}, "We decided on the <mark>migration</mark> plan."},
		{"case and accents are ignored", "Café Crème tonight", []string{"cafe", "CREME"}, "<mark>Café</mark> <mark>Crème</mark> tonight"},
		{"every match is marked", "plan A, plan B", []string{"plan"}, "<mark>plan</mark> A, <mark>plan</mark> B"},
		{"a code as written", "Fixes ENG-1234 (see #238)", []string{"ENG-1234", "#238"}, "Fixes <mark>ENG-1234</mark> (see <mark>#238</mark>)"},
		{"no match shows the start", "Status card only", []string{"zzz"}, "Status card only"},
		{"line breaks are spaces", "one\n\ntwo\tthree", []string{"two"}, "one <mark>two</mark> three"},
		{"a body can't forge a mark", "<mark>x</mark> hello", []string{"hello"}, "x <mark>hello</mark>"},
		{"a long body is cut around the match", long + "needle " + long, []string{"needle"}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := domain.Snippet(c.body, c.terms)
			if c.want != "" && got != c.want {
				t.Fatalf("got %q, want %q", got, c.want)
			}
			if c.want == "" {
				if !strings.Contains(got, "<mark>needle</mark>") || !strings.HasPrefix(got, "…") || !strings.HasSuffix(got, "…") {
					t.Fatalf("a cut snippet marks the match and shows both ends cut: %q", got)
				}
				if n := utf8.RuneCountInString(strings.NewReplacer("<mark>", "", "</mark>", "").Replace(got)); n > domain.SnippetWidth+4 {
					t.Fatalf("snippet is %d characters", n)
				}
			}
		})
	}
}

func TestSnippetOfAnEmptyBodyIsEmpty(t *testing.T) {
	if got := domain.Snippet("", []string{"x"}); got != "" {
		t.Fatalf("%q", got)
	}
}
