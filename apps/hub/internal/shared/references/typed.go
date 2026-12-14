package references

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Typed is a pull request or an issue as a person types it for a command's `reference` argument (#732): `owner/repo#12`, `#12`,
// `12`, its GitHub URL, or a Linear issue's key or URL (`ENG-1234`). Repo is empty for a bare number: the thread's repo, or the
// thread's one reference with that number, says which (the hub decides).
type Typed struct {
	Kind   string // KindPullRequest or KindIssue from a URL; KindEither otherwise; KindIssue for a Linear issue
	Repo   string // acme/web-app; "" for a bare number or a Linear issue
	Number int
	Linear string // ENG-1234 for a Linear issue, "" otherwise
}

var (
	typedShortRE  = regexp.MustCompile(`^(` + refOwner + `/` + refRepo + `)#(` + refNumber + `)$`)
	typedBareRE   = regexp.MustCompile(`^#?(` + refNumber + `)$`)
	typedLinearRE = regexp.MustCompile(`^(?i:(` + linearTeam + `))-(` + linearNumber + `)$`)
	typedLinURLRE = regexp.MustCompile(`^https?://(?:www\.)?linear\.app/[A-Za-z0-9_-]+/issue/((?i:` + linearTeam + `))-(` + linearNumber + `)(?:[/?#][^\s]*)?$`)
)

// ParseTyped reads a typed reference; false for anything else (text, a commit, another host, two references).
func ParseTyped(v string) (Typed, bool) {
	v = strings.TrimSpace(v)
	if r, ok := OfURL(v); ok {
		return Typed{Kind: r.Kind, Repo: r.Repo, Number: r.Number}, true
	}
	if m := typedShortRE.FindStringSubmatch(v); m != nil {
		n, _ := strconv.Atoi(m[2])
		return Typed{Kind: KindEither, Repo: m[1], Number: n}, true
	}
	if m := typedBareRE.FindStringSubmatch(v); m != nil {
		n, _ := strconv.Atoi(m[1])
		return Typed{Kind: KindEither, Number: n}, true
	}
	m := typedLinearRE.FindStringSubmatch(v)
	if m == nil {
		m = typedLinURLRE.FindStringSubmatch(v)
	}
	if m != nil {
		n, _ := strconv.Atoi(m[2])
		ref := LinearRef{Team: strings.ToUpper(m[1]), Number: n}
		return Typed{Kind: KindIssue, Number: n, Linear: ref.Identifier()}, true
	}
	return Typed{}, false
}

// Key is the item's key as the thread's references have it: `acme/web-app#12` (lower case) or `linear:eng-1234`; "" for a bare
// number, which has no repo yet.
func (t Typed) Key() string {
	switch {
	case t.Linear != "":
		return "linear:" + strings.ToLower(t.Linear)
	case t.Repo == "":
		return ""
	}
	return strings.ToLower(t.Repo) + "#" + strconv.Itoa(t.Number)
}

// Label is the short form: `acme/web-app#12`, `#12` without a repo, `ENG-1234`.
func (t Typed) Label() string {
	if t.Linear != "" {
		return t.Linear
	}
	return t.Repo + "#" + strconv.Itoa(t.Number)
}

// InRepo is the typed number in repo (a bare one taking its thread's repo), with its link on github.com.
func (t Typed) InRepo(repo string) Reference {
	return newReference(t.Kind, repo, strconv.Itoa(t.Number))
}

// CI is what the checks of a pull request add up to (ADR-0037 decision 4): running, passed or failed, with the counts.
type CI struct {
	State               string
	Done, Total, Failed int
}

// maxLineTitle bounds the title a Line carries.
const maxLineTitle = 200

// Line is a pull request or an issue on one line, for a command's prompt (#732): `acme/web-app#812 Fix login (open, CI passed)`.
// The title is external text: it is kept to one line and clipped, and the prompt says it is data.
func Line(label, title, state string, ci *CI) string {
	var b strings.Builder
	b.WriteString(label)
	if t := strings.Join(strings.Fields(title), " "); t != "" {
		if r := []rune(t); len(r) > maxLineTitle {
			t = string(r[:maxLineTitle-1]) + "…"
		}
		b.WriteString(" " + t)
	}
	if state == "" || state == "unknown" {
		state = "state unknown"
	}
	parts := []string{state}
	if ci != nil && ci.State != "" {
		parts = append(parts, ciText(*ci))
	}
	b.WriteString(" (" + strings.Join(parts, ", ") + ")")
	return b.String()
}

func ciText(ci CI) string {
	switch ci.State {
	case "passed":
		return "CI passed"
	case "failed":
		return fmt.Sprintf("CI failed: %d of %d checks", ci.Failed, ci.Total)
	case "running":
		return fmt.Sprintf("CI running: %d of %d checks done", ci.Done, ci.Total)
	}
	return "CI " + ci.State
}
