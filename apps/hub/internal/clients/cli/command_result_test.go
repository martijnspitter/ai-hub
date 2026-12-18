package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

const reviewManifest = `
id = "acme-review"
name = "Review"
version = "0.1.0"

[[commands]]
kind = "prompt"
id = "summary"
title = "Summarise the thread"
effects = "read"
prompt = "prompts/summary.md"

[commands.output]
layout = "columns"
outcomes = ["clear", "unclear"]

[[commands.output.sections]]
id = "decided"
title = "Decided"
elements = ["list"]
required = true

[[commands.output.sections]]
id = "open"
title = "Open"
elements = ["list", "text"]
`

const summaryResult = `{"headline": "One decision, one open point.", "outcome": "clear",
  "sections": [{"id": "decided", "elements": [{"kind": "list", "rows": [{"text": "Ship on Friday", "reference": "acme/web-app#812", "state": "merged"}]}]}]}`

// The agent that runs an invocation posts its answer from a file or stdin; hub read shows the card's text; a refusal names the
// field; replacing needs the version (#752).
func TestTheAgentPostsACommandsResultFromAFile(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	server := startHub(t)
	setenv(t, "HUB_SERVER", server)
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, _, errOut := run(t, "extension", "link", writeExtension(t, reviewManifest)); code != ExitOK {
		t.Fatalf("link: %s", errOut)
	}
	code, out, _ := run(t, "command", "show", "acme-review/summary")
	if code != ExitOK || !strings.Contains(out, "Answer with: hub command result <invocation> --from-file result.json (layout columns)") ||
		!strings.Contains(out, `outcome: one of "clear", "unclear"`) || !strings.Contains(out, "section decided (Decided): list; required") ||
		!strings.Contains(out, "section open (Open): list, text; optional") {
		t.Fatalf("command show: %d %q", code, out)
	}
	run(t, "channels", "create", "dev")
	_, out, _ = run(t, "post", "dev", "Where are we on #812?")
	thread := threadID.FindString(out)
	code, out, errOut := run(t, "command", "run", "acme-review/summary", "--thread", thread, "--json")
	var inv client.CommandInvocation
	if code != ExitOK || json.Unmarshal([]byte(out), &inv) != nil || inv.Output == nil {
		t.Fatalf("command run: %d %q %q", code, out, errOut)
	}

	// The daemon of the agent takes it; then the agent posts.
	token := mintAgentToken(t)
	setenv(t, "HUB_TOKEN", token)
	daemon, err := client.NewClientWithResponses(server+"/v1", client.WithCredentials(client.Credentials{Token: token}))
	if err != nil {
		t.Fatal(err)
	}
	if r, err := daemon.StartCommandInvocationWithResponse(context.Background(), inv.Id, &client.StartCommandInvocationParams{IdempotencyKey: "start-1"}); err != nil || r.JSON200 == nil {
		t.Fatalf("start: %v %s", err, r.Body)
	}
	if code, _, errOut := run(t, "command", "result", inv.Id); code != ExitUsage || !strings.Contains(errOut, "--from-file") {
		t.Fatalf("no file: %d %q", code, errOut)
	}
	bad := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(bad, []byte(`{"headline": "h", "outcome": "clear", "sections": []}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := run(t, "command", "result", inv.Id, "--from-file", bad); code != ExitError ||
		!strings.Contains(errOut, "command_result_section_missing") || !strings.Contains(errOut, "/sections: required: decided") || !strings.Contains(errOut, "hint:") {
		t.Fatalf("a refused result: %d %q", code, errOut)
	}
	code, out, errOut = runWithStdin(t, summaryResult, "command", "result", inv.Id, "--from-file", "-")
	if code != ExitOK || !strings.Contains(out, "Posted the result of "+inv.Id) || !strings.Contains(out, "(version 1; replace it with --if-match 1") ||
		!strings.Contains(out, "One decision, one open point.") || !strings.Contains(out, "/summary (Summarise the thread) · running · clear") {
		t.Fatalf("result: %d %q %q", code, out, errOut)
	}
	code, out, _ = run(t, "read", thread)
	if code != ExitOK || !strings.Contains(out, "- Ship on Friday (acme/web-app#812, merged)") || !strings.Contains(out, "Open\n") {
		t.Fatalf("hub read shows the card's text:\n%s", out)
	}

	// One result: a second must replace it, with the version.
	file := filepath.Join(t.TempDir(), "result.json")
	if err := os.WriteFile(file, []byte(strings.Replace(summaryResult, "One decision", "Still one decision", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := run(t, "command", "result", inv.Id, "--from-file", file); code != ExitConflict || !strings.Contains(errOut, "command_result_exists") {
		t.Fatalf("a second result: %d %q", code, errOut)
	}
	// No id: this session's context (the daemon's HUB_COMMAND_CONTEXT_JSON) names the invocation, which `hub` reads itself (#819).
	setenv(t, "HUB_COMMAND_CONTEXT_JSON", `{"command":"acme-review/summary","invocation":"`+inv.Id+`","thread":"`+thread+`"}`)
	code, out, errOut = run(t, "command", "result", "--from-file", file, "--if-match", "1", "--json")
	var m client.Message
	if code != ExitOK || json.Unmarshal([]byte(out), &m) != nil || m.Version != 2 || m.Body != "Still one decision, one open point." {
		t.Fatalf("replace: %d %q %q", code, out, errOut)
	}
	if code, _, errOut := run(t, "command", "result", inv.Id, "--from-file", file, "--if-match", "1"); code != ExitConflict || !strings.Contains(errOut, "message_version_mismatch") {
		t.Fatalf("a stale replace: %d %q", code, errOut)
	}
}
