package hubcommands_test

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/hubcommands"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
)

// The commands of ADR-0038 amendment 1 (nine), plus `show-me-branch` (round 12), in the manifest's order.
var want = []string{"gate", "standup", "summarize", "review", "ci", "decide", "release-notes", "explain", "show-me", "show-me-branch"}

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
		if !strings.Contains(h.Prompts[id], "```mermaid") {
			t.Errorf("%s answers with Mermaid diagrams", id)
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
