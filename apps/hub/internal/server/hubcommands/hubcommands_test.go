package hubcommands_test

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/hubcommands"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/extensions/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
)

// The commands of ADR-0038 amendment 1 (nine), plus `show-me-branch` (round 12) and `design` (#786), in the manifest's order.
var want = []string{"gate", "standup", "summarize", "review", "ci", "decide", "release-notes", "explain", "show-me", "show-me-branch", "design"}

// The source (packages/hub-commands) and the embedded copy pass everything a hub extension must: extmanifest, the rules of a
// hub extension and the secret guard. Every command only reads, says so, and asks only for placeholders a run fills.
func TestTheHubExtensionIsValid(t *testing.T) {
	t.Parallel()
	if _, err := hubcommands.FromFS(os.DirFS("../../../../../packages/hub-commands")); err != nil {
		t.Fatalf("the source: %v", err)
	}
	h, err := hubcommands.Load()
	if err != nil {
		t.Fatalf("the embedded one (make assets): %v", err)
	}
	var ids []string
	for _, c := range h.Commands {
		ids = append(ids, c.ID)
	}
	if h.ID != "hub" || !slices.Equal(ids, want) {
		t.Fatalf("the hub extension: id %q, commands %v", h.ID, ids)
	}
	known := regexp.MustCompile(`\{\{(thread|invoker|command|arg\.([a-z][a-z0-9-]*))\}\}`)
	anyPlaceholder := regexp.MustCompile(`\{\{[^}]*\}\}`)
	for _, c := range h.Commands {
		if c.Effects != extmanifest.EffectsRead || c.Kind != extmanifest.KindPrompt {
			t.Errorf("%s: the hub's commands are prompt commands that only read, got %s/%s", c.ID, c.Kind, c.Effects)
		}
		text := h.Prompts[c.ID]
		declared := map[string]bool{}
		for _, a := range c.Args {
			declared[a.ID] = true
			if !a.Required && a.Default == "" {
				t.Errorf("%s: the optional argument %s needs a default, or its placeholder shows as written", c.ID, a.ID)
			}
		}
		for _, p := range anyPlaceholder.FindAllString(text, -1) {
			sub := known.FindStringSubmatch(p)
			if sub == nil || (sub[2] != "" && !declared[sub[2]]) {
				t.Errorf("%s: the prompt uses %s, which a run doesn't fill", c.ID, p)
			}
		}
		if !strings.Contains(text, "You only") {
			t.Errorf("%s: a read command's prompt says what the agent may not do (\"You only advise …\")", c.ID)
		}
	}
	for _, id := range []string{"show-me", "show-me-branch"} {
		if !strings.Contains(h.Prompts[id], "Mermaid") || !strings.Contains(h.Prompts[id], "`diagram` element") {
			t.Errorf("%s answers with Mermaid diagram elements", id)
		}
	}
}

// Every prompt passes the secret guard when hub-server starts: one that looks like it holds a credential stops the start, and
// the error names the command without repeating the secret.
func TestAPromptThatLooksLikeASecretIsRefused(t *testing.T) {
	t.Parallel()
	manifest := `id = "hub"
name = "Hub"
version = "1.0.0"

[[commands]]
kind = "prompt"
id = "deploy"
title = "Deploy"
description = "Deploy."
effects = "read"
prompt = "prompts/deploy.md"
`
	// A fake value in the shape of a GitHub token, assembled here so this file holds none.
	fake := "gh" + "p_" + strings.Repeat("A1b2C3d4E5", 4)[:36]
	fsys := fstest.MapFS{
		"hub-extension.toml": {Data: []byte(manifest)},
		"prompts/deploy.md":  {Data: []byte("Deploy with the token " + fake + " and say so.")},
	}
	_, err := hubcommands.FromFS(fsys)
	if err == nil || !strings.Contains(err.Error(), "deploy") || !strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), fake) {
		t.Fatalf("a prompt with a secret: %v", err)
	}
	fsys["prompts/deploy.md"] = &fstest.MapFile{Data: []byte("Deploy and say so.")}
	if _, err := hubcommands.FromFS(fsys); err != nil {
		t.Fatalf("a clean prompt: %v", err)
	}
}

// Every hub command answers with one result card (ADR-0038 amendment 2, #752): it declares its output, and its prompt says how to
// post it (`hub command result`) and names every section and outcome the output declares, so the two can't drift apart.
func TestEveryHubCommandDeclaresItsOutputAndItsPromptSaysHowToAnswer(t *testing.T) {
	t.Parallel()
	h, err := hubcommands.FromFS(os.DirFS("../../../../../packages/hub-commands"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range h.Commands {
		text := h.Prompts[c.ID]
		if c.Output == nil {
			t.Errorf("%s: declares no [commands.output]", c.ID)
			continue
		}
		if !strings.Contains(text, "hub command result") {
			t.Errorf("%s: the prompt doesn't say to post the answer with `hub command result`", c.ID)
		}
		if !strings.Contains(text, "hub command show hub/"+c.ID) {
			t.Errorf("%s: the prompt doesn't point at `hub command show hub/%s` for the declared sections", c.ID, c.ID)
		}
		required := 0
		for _, sec := range c.Output.Sections {
			if !strings.Contains(text, "`"+sec.ID+"`") {
				t.Errorf("%s: the prompt doesn't name the section `%s`", c.ID, sec.ID)
			}
			if sec.Required {
				required++
			}
		}
		if required == 0 && c.ID != "release-notes" {
			t.Errorf("%s: no section is required, so the hub can't refuse an empty answer", c.ID)
		}
		for _, o := range c.Output.Outcomes {
			if !strings.Contains(text, "`"+o+"`") {
				t.Errorf("%s: the prompt doesn't name the outcome `%s`", c.ID, o)
			}
		}
	}
}

// The two shapes the owner picked (#752, ADR-0038 amendment 2): /standup in columns, /review in tabs with a verdict.
func TestStandupIsInColumnsAndReviewInTabsWithAVerdict(t *testing.T) {
	t.Parallel()
	h, err := hubcommands.FromFS(os.DirFS("../../../../../packages/hub-commands"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]*extmanifest.Output{}
	for _, c := range h.Commands {
		out[c.ID] = c.Output
	}
	ids := func(o *extmanifest.Output) (got []string) {
		for _, s := range o.Sections {
			got = append(got, s.ID)
		}
		return got
	}
	if o := out["standup"]; o.Layout != extmanifest.LayoutColumns || !slices.Equal(ids(o), []string{"yesterday", "today", "needs-you"}) || len(o.Outcomes) != 0 {
		t.Errorf("standup: %+v", o)
	}
	o := out["review"]
	if o.Layout != extmanifest.LayoutTabs || !slices.Equal(ids(o), []string{"overview", "diagrams", "changes", "findings"}) ||
		!slices.Equal(o.Outcomes, []string{"ready", "ready after small fixes", "needs another round"}) {
		t.Errorf("review: %+v", o)
	}
	if got := o.Section("changes").Elements; !slices.Equal(got, []string{"diff", "code"}) {
		t.Errorf("review changes allows %v", got)
	}
}

// The example in a prompt is an answer the hub accepts: an agent that copies its shape is not refused.
func TestThePromptsExamplesAreAnswersTheHubAccepts(t *testing.T) {
	t.Parallel()
	h, err := hubcommands.FromFS(os.DirFS("../../../../../packages/hub-commands"))
	if err != nil {
		t.Fatal(err)
	}
	example := regexp.MustCompile(`(?s)<<'EOF'\n(.*?)\nEOF\n`)
	for _, c := range h.Commands {
		m := example.FindStringSubmatch(h.Prompts[c.ID])
		if m == nil {
			if c.ID == "standup" || c.ID == "review" {
				t.Errorf("%s: its prompt shows an example answer", c.ID)
			}
			continue
		}
		answer, err := cards.ParseCommandResultAnswer([]byte(m[1]))
		if err != nil {
			t.Errorf("%s: the example isn't a valid answer: %v", c.ID, err)
			continue
		}
		inv := domain.Invocation{ID: "cmi_1", AgentID: "agt_anna", ThreadID: "msg_t", State: domain.StateRunning, Output: c.Output}
		if _, err := domain.PostResult(inv, domain.ResultPost{Answer: answer, MessageID: "msg_r"}); err != nil {
			t.Errorf("%s: the hub would refuse the example: %v", c.ID, err)
		}
	}
}
