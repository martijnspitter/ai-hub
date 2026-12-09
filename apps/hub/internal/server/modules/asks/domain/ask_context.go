package domain

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// The context of an ask (#609): what a person needs to decide it without a follow-up question. An agent asking a
// person must hand it all over; people asking may leave it out.

// Limits of the context, in line with a message's body (messaging MaxBody = 10,000).
const (
	MaxContext        = 10000
	MaxAnalysis       = 4000 // per option
	MaxRecommendation = 4000
	MaxNoCodeReason   = 300
)

// OptionAnalysis is what choosing one option means: Markdown with its pros, cons, consequences, effort, risk and
// reversibility. Option is one of the ask's options (for an approve ask: approve or deny).
type OptionAnalysis struct {
	Option   string `json:"option"`
	Analysis string `json:"analysis"`
}

// ContextFields are the ask.created payload keys that hold the ask's context: like QuestionFields they are blanked
// when the question message is deleted, whatever the ask's state.
var ContextFields = []string{"context", "analyses", "recommendation", "no_code_reason"}

const (
	codeContextIncomplete = "ask_context_incomplete"
	agentPrefix           = "agt_"
)

// checkContext normalizes the context of n (trimmed; analyses in the order of the options, spelled like them) and
// checks its limits.
func (n NewAsk) checkContext() (NewAsk, error) {
	n.Context, n.Recommendation, n.NoCodeReason = strings.TrimSpace(n.Context), strings.TrimSpace(n.Recommendation), strings.TrimSpace(n.NoCodeReason)
	for _, l := range []struct {
		text      string
		max       int
		code, msg string
	}{
		{n.Context, MaxContext, "context_too_long", "the context is longer than 10,000 characters"},
		{n.Recommendation, MaxRecommendation, "recommendation_too_long", "the recommendation is longer than 4,000 characters"},
		{n.NoCodeReason, MaxNoCodeReason, "no_code_reason_too_long", "the no_code_reason is longer than 300 characters"},
	} {
		if utf8.RuneCountInString(l.text) > l.max {
			return NewAsk{}, kernel.Invalid(l.code, l.msg, "Shorten it; link to the code, issues and PRs instead of pasting them.")
		}
	}
	analyses, err := n.normalizedAnalyses()
	if err != nil {
		return NewAsk{}, err
	}
	n.Analyses = analyses
	return n, nil
}

// normalizedAnalyses spells every analysis' option like the ask's own option, in their order; blank ones are dropped.
func (n NewAsk) normalizedAnalyses() ([]OptionAnalysis, error) {
	byOption := make(map[int]string)
	for _, a := range n.Analyses {
		i := slices.IndexFunc(n.Options, func(o string) bool { return strings.EqualFold(o, strings.TrimSpace(a.Option)) })
		if i < 0 {
			hint := "Analyse one of the ask's options: " + strings.Join(n.Options, ", ") + "."
			if len(n.Options) == 0 {
				hint = "Only choice and approve asks have options to analyse; put the analysis in the context."
			}
			return nil, kernel.Invalid("unknown_analysis_option", "an analysis names an option the ask doesn't have: "+a.Option, hint)
		}
		if _, dup := byOption[i]; dup {
			return nil, kernel.Invalid("duplicate_analysis", "two analyses are for the same option: "+n.Options[i], "Give every option one analysis.")
		}
		text := strings.TrimSpace(a.Analysis)
		if utf8.RuneCountInString(text) > MaxAnalysis {
			return nil, kernel.Invalid("analysis_too_long", "the analysis of "+n.Options[i]+" is longer than 4,000 characters",
				"Shorten it; link to the details.")
		}
		byOption[i] = text
	}
	var out []OptionAnalysis
	for i, o := range n.Options {
		if text := byOption[i]; text != "" {
			out = append(out, OptionAnalysis{Option: o, Analysis: text})
		}
	}
	return out, nil
}

// RequireContext is what an agent must hand over when it asks a person: a context, an analysis of every option (of
// an approve ask: of approving), a recommendation, and a diagram and a code block unless no_code_reason says why no
// code is involved. The error names exactly what is missing. People asking are not held to it. It runs on a
// validated ask (ValidateShape), and the app calls it once the thread is found, so that a thread the asker can't see
// is 404 before anything is said about the ask.
func (n NewAsk) RequireContext() error {
	if !strings.HasPrefix(n.AskedBy, agentPrefix) {
		return nil
	}
	var missing []string
	if n.Context == "" {
		missing = append(missing, "the context: the situation, what is at stake, what you found, with links to the code, PRs and issues (context)")
	}
	for _, o := range n.analysedOptions() {
		if !slices.ContainsFunc(n.Analyses, func(a OptionAnalysis) bool { return a.Option == o }) {
			missing = append(missing, `an analysis for the option "`+o+`": what it means, its pros, cons, consequences, effort, risk and reversibility (analyses)`)
		}
	}
	if n.Recommendation == "" {
		missing = append(missing, "your recommendation: which option you would pick, and why (recommendation)")
	}
	if n.NoCodeReason == "" {
		diagram, code := n.fences()
		if !diagram {
			missing = append(missing, "a diagram: a mermaid or vega-lite fenced block in the context or an analysis")
		}
		if !code {
			missing = append(missing, "a code block: a fenced code example in the context or an analysis")
		}
		if !diagram || !code {
			missing = append(missing, "(or, only when no code is involved at all, say why in no_code_reason)")
		}
	}
	if len(missing) == 0 {
		return nil
	}
	err := kernel.Invalid(codeContextIncomplete, "an agent's ask for a person must carry what they need to decide it",
		"Add: "+strings.Join(missing, "; ")+". Write it all in one file with hub ask create --from-file (hub ask template).")
	return err
}

// analysedOptions are the options that need an analysis: all of a choice ask's, and approve's approve (what
// approving means; the analysis of deny is optional).
func (n NewAsk) analysedOptions() []string {
	switch n.Kind {
	case KindChoice:
		return n.Options
	case KindApprove:
		return []string{AnswerApprove}
	}
	return nil
}

// fences reports whether the context and the analyses hold a diagram fence (mermaid or vega-lite) and a fenced code
// block (any other, with something in it).
func (n NewAsk) fences() (diagram, code bool) {
	texts := []string{n.Context}
	for _, a := range n.Analyses {
		texts = append(texts, a.Analysis)
	}
	for _, t := range texts {
		for _, f := range markdownFences(t) {
			if strings.TrimSpace(f.body) == "" {
				continue
			}
			switch strings.ToLower(f.lang) {
			case "mermaid", "vega-lite", "vegalite":
				diagram = true
			default:
				code = true
			}
		}
	}
	return diagram, code
}

type fence struct{ lang, body string }

// markdownFences lists the fenced code blocks of Markdown: lines that start (up to three spaces in) with three or
// more backticks or tildes open one, a line of at least as many of the same character closes it, and an unclosed
// one runs to the end.
func markdownFences(md string) []fence {
	var out []fence
	var cur *fence
	var char byte
	var width int
	var body []string
	finish := func() {
		cur.body = strings.Join(body, "\n")
		out = append(out, *cur)
		cur, body = nil, nil
	}
	for _, line := range strings.Split(md, "\n") {
		trimmed := strings.TrimLeft(strings.TrimRight(line, "\r"), " ")
		indented := len(strings.TrimRight(line, "\r")) - len(trimmed)
		c, w := fenceRun(trimmed)
		switch {
		case cur != nil && indented < 4 && c == char && w >= width && strings.TrimSpace(trimmed[w:]) == "":
			finish()
		case cur != nil:
			body = append(body, line)
		case indented < 4 && w >= 3 && (c != '`' || !strings.Contains(trimmed[w:], "`")):
			char, width = c, w
			info := strings.Fields(trimmed[w:])
			cur = &fence{}
			if len(info) > 0 {
				cur.lang = strings.TrimLeft(info[0], "{.")
				cur.lang = strings.TrimRight(cur.lang, "}")
			}
		}
	}
	if cur != nil {
		finish()
	}
	return out
}

// fenceRun is the fence character at the start of s and how often it repeats (0 when s doesn't start with one).
func fenceRun(s string) (byte, int) {
	if s == "" || s[0] != '`' && s[0] != '~' {
		return 0, 0
	}
	n := 0
	for n < len(s) && s[n] == s[0] {
		n++
	}
	return s[0], n
}
