package cli

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The ask file (#609): one Markdown file that carries a whole ask, for `hub ask create --from-file`. An agent asking a
// person must hand over the context to decide (the hub refuses otherwise), and that is more than flags carry.
//
//	---
//	to: anna
//	kind: choice
//	question: Which store do the asks use?
//	---
//	## Context
//	…
//	## Option: Postgres
//	…
//	## Recommendation
//	…
//	## No code            (optional)
//	…

// askFile is a parsed ask file.
type askFile struct {
	to             []string
	kind           string
	question       string
	thread         string
	consequence    string
	irreversible   bool
	expires        time.Duration
	context        string
	options        []string // the labels of the `## Option:` sections, in order
	analyses       []client.AskOptionAnalysis
	recommendation string
	noCodeReason   string
}

// askFileTemplate is what `hub ask template` prints: a complete choice ask to fill in. Lines that are an HTML comment
// are guidance: the parser drops them.
const askFileTemplate = `---
to: anna
kind: choice
question: Which store do the asks use?
# thread: msg_…        (ask in this thread; without it, in your direct conversation with the people asked; an agent's is its owner's)
# consequence: One line on what happens when it is chosen or approved.
# irreversible: true
---

<!-- A person must be able to decide this without asking you anything. Write it all here. -->
<!-- The question above and the option names fit on a phone; everything else goes in the sections. -->
<!-- Use ### for headings inside a section; ## starts the next section. -->

## Context

<!-- The situation, what is at stake, what you found, constraints. Link the code, PRs and issues. -->
The asks need a read model. The hub already runs Postgres (ADR-0015).

<!-- A diagram (mermaid or vega-lite) and a code example, here or in an option. -->
` + "```mermaid" + `
graph LR
  Event --> Projector --> Table
` + "```" + `

` + "```sql" + `
CREATE TABLE asks (id text PRIMARY KEY);
` + "```" + `

## Option: Postgres

<!-- Per option: what it means, pros, cons, consequences (code, users, other teams), effort, risk, reversibility. -->
**Pros:** nothing new to run. **Cons:** none found. **Effort:** one migration. **Risk:** low. **Reversible:** yes.

## Option: SQLite

**Pros:** none here. **Cons:** a second datastore to back up and operate. **Effort:** a new adapter. **Risk:** medium. **Reversible:** no.

## Recommendation

<!-- Which option you would pick, and why. -->
Postgres: it is already the only datastore.

<!-- Only when no code is involved at all (a naming decision, say), add a "No code" section (## then No code) saying why. -->
<!-- Then the diagram and the code example are not required. An approve ask has one option section: ## Option: approve. -->
`

// parseAskFile reads an ask file. Its errors say what to fix.
func parseAskFile(text string) (askFile, error) {
	front, body, err := splitFrontMatter(text)
	if err != nil {
		return askFile{}, err
	}
	var f askFile
	if err := f.readFront(front); err != nil {
		return askFile{}, err
	}
	if err := f.readSections(body); err != nil {
		return askFile{}, err
	}
	return f, nil
}

func fileErr(msg, hint string) error { return &exitError{code: ExitUsage, msg: msg, hint: hint} }

// splitFrontMatter cuts the `---` block at the top off the file.
func splitFrontMatter(text string) (front []string, body string, err error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i >= len(lines) || strings.TrimSpace(lines[i]) != "---" {
		return nil, "", fileErr("the ask file must start with a --- front matter block (to, kind, question)", "print a template with: hub ask template")
	}
	for j := i + 1; j < len(lines); j++ {
		if strings.TrimSpace(lines[j]) == "---" {
			return lines[i+1 : j], strings.Join(lines[j+1:], "\n"), nil
		}
	}
	return nil, "", fileErr("the ask file's front matter is not closed with ---", "close it with a line of three dashes before ## Context")
}

// readFront reads `key: value` lines; blank lines and # comments are skipped. A value may be in double quotes.
func (f *askFile) readFront(lines []string) error {
	seen := map[string]bool{}
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		key, value = strings.ToLower(strings.TrimSpace(key)), unquote(strings.TrimSpace(value))
		if !ok || key == "" {
			return fileErr("front matter line is not key: value: "+preview(line, 60), "write one key per line, e.g. to: anna")
		}
		if seen[key] {
			return fileErr("front matter has "+key+" twice", "keep one")
		}
		seen[key] = true
		if err := f.setFront(key, value); err != nil {
			return err
		}
	}
	return nil
}

func (f *askFile) setFront(key, value string) error {
	switch key {
	case "to":
		for _, h := range strings.Split(strings.Trim(value, "[]"), ",") {
			if h = strings.TrimSpace(unquote(strings.TrimSpace(h))); h != "" {
				f.to = append(f.to, h)
			}
		}
	case "kind":
		f.kind = value
	case "question":
		f.question = value
	case "thread":
		f.thread = value
	case "consequence":
		f.consequence = value
	case "irreversible":
		b, err := strconv.ParseBool(strings.ToLower(value))
		if err != nil {
			return fileErr("irreversible must be true or false, not "+preview(value, 20), "")
		}
		f.irreversible = b
	case "expires":
		d, err := time.ParseDuration(value)
		if err != nil || d <= 0 {
			return fileErr("expires must be a duration such as 4h, not "+preview(value, 20), "")
		}
		f.expires = d
	default:
		return fileErr("unknown front matter key "+preview(key, 30), "the keys are to, kind, question, thread, consequence, irreversible and expires")
	}
	return nil
}

func unquote(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		if u, err := strconv.Unquote(s); err == nil {
			return u
		}
		return s[1 : len(s)-1]
	}
	return s
}

// readSections splits the body at its `## ` headings (outside code fences): Context, Option: <label>,
// Recommendation, No code. Lines that are a whole HTML comment are guidance and dropped.
func (f *askFile) readSections(body string) error {
	var name string
	var buf []string
	have := map[string]bool{}
	flush := func() error {
		text := strings.TrimSpace(strings.Join(buf, "\n"))
		buf = nil
		return f.setSection(name, text, have)
	}
	inFence, fenceMark := false, ""
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if mark := fenceStart(trimmed); mark != "" {
			switch {
			case !inFence:
				inFence, fenceMark = true, mark
			case strings.HasPrefix(trimmed, fenceMark) && strings.Trim(trimmed, fenceMark[:1]) == "":
				inFence = false
			}
		}
		switch {
		case inFence:
			buf = append(buf, line)
		case strings.HasPrefix(trimmed, "## "):
			if err := flush(); err != nil {
				return err
			}
			name = strings.TrimSpace(trimmed[3:])
		case strings.HasPrefix(trimmed, "<!--") && strings.HasSuffix(trimmed, "-->"):
		default:
			buf = append(buf, line)
		}
	}
	if err := flush(); err != nil {
		return err
	}
	return nil
}

// fenceStart is the opening run of backticks or tildes of a code fence line ("" when it is none).
func fenceStart(trimmed string) string {
	for _, c := range []string{"`", "~"} {
		n := len(trimmed) - len(strings.TrimLeft(trimmed, c))
		if n >= 3 {
			return strings.Repeat(c, n)
		}
	}
	return ""
}

func (f *askFile) setSection(name, text string, have map[string]bool) error {
	if name == "" { // before the first heading
		if text != "" {
			return fileErr("text before the first ## heading: "+preview(text, 40), "put it under ## Context")
		}
		return nil
	}
	lower := strings.ToLower(name)
	key := lower
	if label, ok := cutFold(name, "option:"); ok {
		key = "option:" + strings.ToLower(label)
	}
	if have[key] {
		return fileErr("the section ## "+name+" appears twice", "keep one")
	}
	have[key] = true
	switch {
	case lower == "context":
		f.context = text
	case lower == "recommendation":
		f.recommendation = text
	case lower == "no code":
		f.noCodeReason = text
	case strings.HasPrefix(lower, "option:"):
		label, _ := cutFold(name, "option:")
		if label == "" {
			return fileErr("## Option: needs the option's name", "write ## Option: <label>, the label you would answer with")
		}
		f.options = append(f.options, label)
		if text != "" {
			f.analyses = append(f.analyses, client.AskOptionAnalysis{Option: label, Analysis: text})
		}
	default:
		return fileErr("unknown section ## "+preview(name, 40),
			"the sections are ## Context, ## Option: <label>, ## Recommendation and ## No code; use ### for headings inside one")
	}
	return nil
}

// cutFold is s without the prefix (compared ignoring case), trimmed.
func cutFold(s, prefix string) (string, bool) {
	if len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix) {
		return strings.TrimSpace(s[len(prefix):]), true
	}
	return "", false
}

// request is the create_ask request of the file. Approve asks have no options of their own: an `## Option: approve`
// section is the analysis of approving.
func (f askFile) request() client.CreateAskRequest {
	req := client.CreateAskRequest{Kind: client.CreateAskRequestKind(f.kind), Question: f.question, For: f.to}
	if req.Kind == "" {
		req.Kind = client.CreateAskKindText
	}
	if f.thread != "" {
		req.ThreadId = &f.thread
	}
	if req.Kind == client.CreateAskKindChoice && len(f.options) > 0 {
		req.Options = &f.options
	}
	if f.expires > 0 {
		req.ExpiresIn = intp(int(f.expires.Round(time.Second).Seconds()))
	}
	for _, v := range []struct {
		text string
		into **string
	}{{f.consequence, &req.Consequence}, {f.context, &req.Context}, {f.recommendation, &req.Recommendation}, {f.noCodeReason, &req.NoCodeReason}} {
		if v.text != "" {
			text := v.text
			*v.into = &text
		}
	}
	if f.irreversible {
		req.Irreversible = &f.irreversible
	}
	if len(f.analyses) > 0 {
		req.Analyses = &f.analyses
	}
	return req
}

// readAskFile reads path ("-": stdin) and parses it.
func readAskFile(path string, stdin io.Reader) (askFile, error) {
	var raw []byte
	var err error
	if path == "-" {
		raw, err = io.ReadAll(io.LimitReader(stdin, 1<<20))
	} else {
		raw, err = os.ReadFile(path)
	}
	if err != nil {
		return askFile{}, fileErr("can't read the ask file: "+err.Error(), "")
	}
	return parseAskFile(string(raw))
}

func newAskTemplateCmd(stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "template",
		Short: "Print the ask file for hub ask create --from-file",
		Long: `Print a complete ask file to fill in and send with hub ask create --from-file. An agent asking a person must hand
over the context to decide, or the hub refuses: a context, an analysis of every option, a recommendation, and a diagram
and a code example (or, when no code is involved at all, a ## No code section saying why).

  hub ask template > ask.md
  hub ask create --from-file ask.md`,
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			_, err := fmt.Fprint(stdout, askFileTemplate)
			return err
		},
	}
}
