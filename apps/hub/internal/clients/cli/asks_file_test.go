package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// #609: hub ask template prints an ask file, and --from-file reads it back.
func TestTheTemplateIsAnAskFileThatParses(t *testing.T) {
	t.Parallel()
	_, template, _ := run(t, "ask", "template")
	if template != askFileTemplate {
		t.Fatal("hub ask template prints the template as it is")
	}
	f, err := parseAskFile(template)
	if err != nil {
		t.Fatal(err)
	}
	if f.kind != "choice" || len(f.to) != 1 || f.to[0] != "anna" || f.question != "Which store do the asks use?" {
		t.Errorf("front matter: %+v", f)
	}
	if len(f.options) != 2 || f.options[0] != "Postgres" || f.options[1] != "SQLite" || len(f.analyses) != 2 {
		t.Errorf("options: %v %v", f.options, f.analyses)
	}
	if !strings.Contains(f.context, "```mermaid") || !strings.Contains(f.context, "```sql") || strings.Contains(f.context, "<!--") {
		t.Errorf("context: %q", f.context)
	}
	if f.recommendation != "Postgres: it is already the only datastore." || f.noCodeReason != "" || f.thread != "" || f.irreversible {
		t.Errorf("recommendation %q, no code %q, thread %q", f.recommendation, f.noCodeReason, f.thread)
	}
	req := f.request()
	if req.Context == nil || req.Recommendation == nil || req.NoCodeReason != nil || req.Options == nil || len(*req.Options) != 2 || req.Analyses == nil || (*req.Analyses)[1].Option != "SQLite" {
		t.Errorf("request: %+v", req)
	}
}

func TestParseAskFile(t *testing.T) {
	t.Parallel()
	f, err := parseAskFile(`
---
to: [anna, "bob"]
kind: approve
question: "May I merge #12?"
thread: msg_01
consequence: Merges it.
irreversible: true
expires: 4h
---
## Context
Why.

### A heading inside
` + "```md\n## Not a section\n```" + `

## Option: approve
Merges it.

## recommendation
Approve.

## No code
A naming decision.
`)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.to) != 2 || f.to[1] != "bob" || f.question != "May I merge #12?" || f.thread != "msg_01" || !f.irreversible || f.expires.Hours() != 4 || f.consequence != "Merges it." {
		t.Errorf("front matter: %+v", f)
	}
	if !strings.Contains(f.context, "### A heading inside") || !strings.Contains(f.context, "## Not a section") || f.recommendation != "Approve." || f.noCodeReason != "A naming decision." {
		t.Errorf("sections: %q %q %q", f.context, f.recommendation, f.noCodeReason)
	}
	// An approve ask's option section is the analysis of approving, not an option of its own.
	if req := f.request(); req.Options != nil || req.Analyses == nil || (*req.Analyses)[0].Option != "approve" {
		t.Errorf("approve request: %+v", req)
	}
	for name, text := range map[string]string{
		"no front matter":     "## Context\nx",
		"front matter open":   "---\nto: anna\n## Context\nx",
		"unknown key":         "---\nto: anna\ncolour: red\n---\n",
		"not key: value":      "---\nto anna\n---\n",
		"unknown section":     "---\nto: anna\n---\n## Pros\nx",
		"duplicate section":   "---\nto: anna\n---\n## Context\nx\n## Context\ny",
		"stray text":          "---\nto: anna\n---\nhello\n## Context\nx",
		"option without name": "---\nto: anna\n---\n## Option:\nx",
		"bad irreversible":    "---\nirreversible: maybe\n---\n",
		"bad expires":         "---\nexpires: soon\n---\n",
	} {
		if _, err := parseAskFile(text); err == nil {
			t.Errorf("%s: parsed", name)
		}
	}
}

// An agent without the context gets the server's 422 and its hint; with the file it can ask; a person can use flags.
func TestAgentAskFromFileAndWithoutContext(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	person(t, "bob@acme.test", "Bob")
	agentToken := mintAgentToken(t)
	setenv(t, "HUB_TOKEN", agentToken)

	// The flags alone are refused for an agent asking a person; the hint says what is missing.
	code, _, errOut := run(t, "ask", "create", "--to", "bob", "--kind", "choice", "--option", "Postgres", "--option", "SQLite", "Which database?")
	if code == ExitOK || !strings.Contains(errOut, "ask_context_incomplete") || !strings.Contains(errOut, "the context") ||
		!strings.Contains(errOut, `option "Postgres"`) || !strings.Contains(errOut, "--from-file") {
		t.Fatalf("flags only: %d %s", code, errOut)
	}

	// The file does it, with --to overriding the file's.
	path := filepath.Join(t.TempDir(), "ask.md")
	_, template, _ := run(t, "ask", "template")
	if err := os.WriteFile(path, []byte(strings.Replace(template, "to: anna", "to: nobody", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := run(t, "ask", "create", "--from-file", path, "--to", "bob", "--json")
	var asked client.Ask
	if code != ExitOK || json.Unmarshal([]byte(out), &asked) != nil || asked.AskedFor[0].Handle != "bob" {
		t.Fatalf("--from-file: %d %s %s", code, out, errOut)
	}

	// hub ask show prints it all (and its alias get).
	for _, cmd := range []string{"show", "get"} {
		code, out, errOut = run(t, "ask", cmd, asked.Id)
		for _, want := range []string{"## Context", "```mermaid", "## Option: Postgres", "## Option: SQLite", "second datastore", "## Recommendation", "Postgres: it is already"} {
			if code != ExitOK || !strings.Contains(out, want) {
				t.Fatalf("hub ask %s lacks %q: %d %s %s", cmd, want, code, out, errOut)
			}
		}
	}
	// A list only points at it.
	if code, out, _ := run(t, "asks", "--all"); code != ExitOK || strings.Contains(out, "## Context") || !strings.Contains(out, "recommends: Postgres") {
		t.Fatalf("hub asks: %d %s", code, out)
	}

	// The flags and the file don't mix, and the file isn't a question.
	if code, _, errOut := run(t, "ask", "create", "--from-file", path, "--kind", "text"); code != ExitUsage || !strings.Contains(errOut, "--kind") {
		t.Fatalf("--kind next to --from-file: %d %s", code, errOut)
	}
	if code, _, errOut := run(t, "ask", "create", "--from-file", path, "a question"); code != ExitUsage || !strings.Contains(errOut, "question") {
		t.Fatalf("a question next to --from-file: %d %s", code, errOut)
	}
	if code, _, errOut := run(t, "ask", "create", "--from-file", filepath.Join(t.TempDir(), "missing.md")); code != ExitUsage || !strings.Contains(errOut, "can't read") {
		t.Fatalf("a missing file: %d %s", code, errOut)
	}
}

// People asking need no context: the flags work as before.
func TestAPersonsAskNeedsNoContext(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	person(t, "bob@acme.test", "Bob")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, out, errOut := run(t, "ask", "create", "--to", "bob", "--kind", "choice", "--option", "Pizza", "--option", "Sushi", "Lunch?"); code != ExitOK {
		t.Fatalf("a person's ask: %d %s %s", code, out, errOut)
	}
}

// agentAskFile is a complete ask file to anna, for tests of an agent's asks that are about something else (#609).
func agentAskFile(kind, question, extraFront string, options ...string) string {
	var b strings.Builder
	b.WriteString("---\nto: anna\nkind: " + kind + "\nquestion: " + question + "\n" + extraFront + "---\n\n## Context\n\nThe situation.\n\n```mermaid\ngraph LR; A-->B\n```\n\n```go\nfunc main() {}\n```\n\n")
	if kind == "approve" {
		options = []string{"approve"}
	}
	for _, o := range options {
		b.WriteString("## Option: " + o + "\n\nWhat " + o + " means.\n\n")
	}
	b.WriteString("## Recommendation\n\nThe first.\n")
	return b.String()
}
