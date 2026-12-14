package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

const oncallManifest = `
id = "acme-oncall"
name = "On-call"
version = "1.0.0"

[[commands]]
kind = "prompt"
id = "handover"
title = "Write the on-call handover"
effects = "read"
prompt = "prompts/summary.md"
`

// An admin offers a folder to everyone (its prompts go to the hub, unlike a link), turns a command off and on again, the default
// set's included, and withdraws the offer. Each change is confirmed on a terminal.
func TestAnAdminOffersAFolderAndTurnsCommandsOffAndOn(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	proxy, sent := recordingProxy(t, startHub(t))
	setenv(t, "HUB_SERVER", proxy)
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK { // the first person: an admin
		t.Fatalf("login: %s", errOut)
	}
	dir := writeExtension(t, oncallManifest)

	// Not on a terminal (an agent's shell), or not confirmed: nothing is sent.
	if code, _, errOut := run(t, "extension", "offer", dir); code != ExitForbidden || !strings.Contains(errOut, "terminal") {
		t.Fatalf("offer off a terminal: %d %q", code, errOut)
	}
	if code, _, errOut := runAtTerminal(t, "no\n", "extension", "offer", dir); code != ExitError || !strings.Contains(errOut, "cancelled") {
		t.Fatalf("offer declined: %d %q", code, errOut)
	}
	if strings.Contains(sent(), "/v1/admin/extensions") {
		t.Fatal("an unconfirmed offer reached the hub")
	}

	code, out, errOut := runAtTerminal(t, "yes\n", "extension", "offer", dir)
	if code != ExitOK || !strings.Contains(out, "Offered acme-oncall 1.0.0") || !strings.Contains(out, "acme-oncall/handover") || !strings.Contains(errOut, "Every member's agent") {
		t.Fatalf("offer: %d %q %q", code, out, errOut)
	}
	// Unlike a link, the prompt goes to the hub: it holds it for everyone.
	if !strings.Contains(sent(), promptMarker) {
		t.Fatal("the offer carried no prompt")
	}
	var cmds []client.Command
	if code, out, _ := run(t, "command", "list", "--json"); code != ExitOK || json.Unmarshal([]byte(out), &cmds) != nil || len(cmds) != 11 ||
		cmds[10].ExtensionId != "acme-oncall" || cmds[10].Source != client.CommandSourceHub {
		t.Fatalf("command list: %d %q", code, out)
	}
	if code, out, _ := run(t, "command", "show", "handover"); code != ExitOK || !strings.Contains(out, promptMarker) || !strings.Contains(out, "prompt from the hub") {
		t.Fatalf("command show: %d %q", code, out)
	}
	// The same version again is refused; the hub says why.
	if code, _, errOut := runAtTerminal(t, "yes\n", "extension", "offer", dir); code == ExitOK || !strings.Contains(errOut, "extension_version_not_newer") {
		t.Fatalf("offering 1.0.0 again: %d %q", code, errOut)
	}

	// Off for everyone, by its full name or a bare id only one of the hub's extensions has; on again.
	if code, out, errOut := runAtTerminal(t, "yes\n", "command", "off", "standup"); code != ExitOK || !strings.Contains(out, "hub/standup is off for everyone") {
		t.Fatalf("command off: %d %q %q", code, out, errOut)
	}
	if code, out, _ := run(t, "extension", "list", "--hub"); code != ExitOK || !hasLine(out, "hub/standup", "off", "default set") ||
		!hasLine(out, "acme-oncall/handover", "1.0.0", "on", "offered") {
		t.Fatalf("extension list --hub: %d %q", code, out)
	}
	if code, out, _ := run(t, "command", "list"); code != ExitOK || strings.Contains(out, "hub/standup") {
		t.Fatalf("command list with standup off: %d %q", code, out)
	}
	if code, _, errOut := run(t, "command", "run", "hub/standup"); code != ExitNotFound {
		t.Fatalf("running a command turned off: %d %q", code, errOut)
	}
	if code, out, _ := runAtTerminal(t, "yes\n", "command", "on", "hub/standup"); code != ExitOK || !strings.Contains(out, "hub/standup is on for everyone") {
		t.Fatalf("command on: %d %q", code, out)
	}
	if code, _, errOut := runAtTerminal(t, "yes\n", "command", "off", "nothing"); code != ExitNotFound || !strings.Contains(errOut, "--hub") {
		t.Fatalf("an unknown command: %d %q", code, errOut)
	}

	if code, out, _ := runAtTerminal(t, "yes\n", "extension", "withdraw", "acme-oncall"); code != ExitOK || !strings.Contains(out, "Withdrew acme-oncall") {
		t.Fatalf("withdraw: %d %q", code, out)
	}
	if code, out, _ := run(t, "command", "list"); code != ExitOK || strings.Contains(out, "acme-oncall") {
		t.Fatalf("command list after the withdrawal: %d %q", code, out)
	}
	if code, _, errOut := runAtTerminal(t, "yes\n", "extension", "withdraw", "hub"); code == ExitOK || !strings.Contains(errOut, "default_extension") {
		t.Fatalf("withdrawing the default set: %d %q", code, errOut)
	}
}

// An agent never changes the hub's extensions, not even confirmed at a terminal: the hub refuses its token.
func TestAnAgentCannotOfferOrTurnCommandsOff(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	dir := writeExtension(t, oncallManifest)
	for _, args := range [][]string{
		{"extension", "offer", dir}, {"extension", "withdraw", "acme-oncall"}, {"command", "off", "hub/standup"}, {"extension", "list", "--hub"},
	} {
		if code, _, errOut := runAtTerminal(t, "yes\n", args...); code != ExitForbidden || !strings.Contains(errOut, "person_only") {
			t.Fatalf("an agent: %v: %d %q", args, code, errOut)
		}
	}
}

func TestOfferRefusesAFolderThatIsNotAPromptExtension(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", "http://127.0.0.1:1") // never reached: the folder is checked first
	setenv(t, "HUB_TOKEN", "")
	script := strings.Replace(oncallManifest, `kind = "prompt"`, `kind = "script"`, 1)
	if code, _, errOut := runAtTerminal(t, "yes\n", "extension", "offer", writeExtension(t, script)); code != ExitUsage || !strings.Contains(errOut, "script") {
		t.Fatalf("a script command: %d %q", code, errOut)
	}
	if code, _, errOut := runAtTerminal(t, "yes\n", "extension", "offer", t.TempDir()); code != ExitUsage || !strings.Contains(errOut, "hub-extension.toml") {
		t.Fatalf("no manifest: %d %q", code, errOut)
	}
}

// hasLine says whether one line of out holds every one of parts.
func hasLine(out string, parts ...string) bool {
	for line := range strings.SplitSeq(out, "\n") {
		all := true
		for _, p := range parts {
			all = all && strings.Contains(line, p)
		}
		if all {
			return true
		}
	}
	return false
}
