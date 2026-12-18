package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

const runContext = `{"command":"hub/review","invocation":"cmi_01abc","thread":"msg_01xyz","message":"msg_01xyz",
 "invoker":{"id":"usr_1","type":"user","handle":"anna","name":"Anna"},"arguments":{"pr":"acme/web-app#812"},
 "references":{"pr":{"kind":"pull_request","label":"acme/web-app#812","repo":"acme/web-app","number":812,"url":"https://github.com/acme/web-app/pull/812","state":"open","in_thread":true}}}`

// `hub command context` prints what HUB_COMMAND_CONTEXT_JSON holds, so an agent that may run only `hub …` never reads the variable (#819).
func TestHubCommandContextPrintsTheRunsContext(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_COMMAND_CONTEXT_JSON", runContext)
	code, out, errOut := run(t, "command", "context")
	if code != ExitOK {
		t.Fatalf("command context: %d %q", code, errOut)
	}
	for _, want := range []string{"invocation: cmi_01abc", "thread: msg_01xyz", "invoker: Anna (@anna, user)", "argument pr: acme/web-app#812", "reference pr: acme/web-app#812"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
	code, out, errOut = run(t, "command", "context", "--json")
	var got struct {
		Invocation string
		References map[string]struct{ Repo string }
	}
	if code != ExitOK || json.Unmarshal([]byte(out), &got) != nil || got.Invocation != "cmi_01abc" || got.References["pr"].Repo != "acme/web-app" {
		t.Fatalf("command context --json: %d %q %q", code, out, errOut)
	}
}

// Outside a command run there is nothing to print or to post for: usage error, with what to do instead; bad JSON is a configuration error.
func TestCommandContextAndResultWithoutARunSaySoCleanly(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_COMMAND_CONTEXT_JSON", "")
	for _, args := range [][]string{{"command", "context"}, {"command", "context", "--json"}, {"command", "result", "--from-file", "-"}} {
		code, out, errOut := runWithStdin(t, `{"headline":"x"}`, args...)
		if code != ExitUsage || out != "" || !strings.Contains(errOut, "this isn't a command run") || !strings.Contains(errOut, "hint: ") || !strings.Contains(errOut, "hub command result cmi_") {
			t.Fatalf("%v: %d %q %q", args, code, out, errOut)
		}
	}
	setenv(t, "HUB_COMMAND_CONTEXT_JSON", "{nope")
	if code, _, errOut := run(t, "command", "context"); code != ExitConfig || !strings.Contains(errOut, "not valid JSON") {
		t.Fatalf("bad JSON: %d %q", code, errOut)
	}
	setenv(t, "HUB_COMMAND_CONTEXT_JSON", `{"command":"hub/review"}`)
	if code, _, errOut := runWithStdin(t, `{"headline":"x"}`, "command", "result", "--from-file", "-"); code != ExitUsage || !strings.Contains(errOut, "names no invocation") {
		t.Fatalf("no invocation: %d %q", code, errOut)
	}
}
