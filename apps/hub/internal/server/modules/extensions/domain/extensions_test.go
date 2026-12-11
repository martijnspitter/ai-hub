package domain

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

type state struct{}

func none(state, kernel.Event) state { return state{} }

var standup = Command{ID: "standup", Kind: "prompt", Title: "Standup", Effects: "write", Args: []Arg{
	{ID: "since", Title: "Since", Type: "choice", Options: []string{"yesterday", "monday"}, Default: "yesterday"},
	{ID: "channel", Title: "Channel", Type: "string", Required: true},
}}

func manifest() extmanifest.Manifest {
	return extmanifest.Manifest{ID: "acme-standup", Name: "Standup", Version: "0.1.0", Commands: []extmanifest.Command{{
		Kind: "prompt", ID: "standup", Title: "Standup", Effects: "write", Prompt: "prompts/standup.md",
		Args: []extmanifest.Arg{{ID: "channel", Title: "Channel", Type: "string", Required: true}},
	}}}
}

func TestRegisterDeclaresTheCatalogWithoutThePromptPath(t *testing.T) {
	want := ExtensionRegistered{UserID: "usr_anna", ExtensionID: "acme-standup", Name: "Standup", Version: "0.1.0", Commands: []Command{{
		ID: "standup", Kind: "prompt", Title: "Standup", Effects: "write",
		Args: []Arg{{ID: "channel", Title: "Channel", Type: "string", Required: true}},
	}}}
	kerneltest.Given(t, state{}, none).When(func(state) ([]kernel.Event, error) { return Register("usr_anna", manifest(), 0, false) }).Then(want)
}

func TestRegisterChecksTheManifestAndTheLimit(t *testing.T) {
	bad := manifest()
	bad.Commands[0].Effects = ""
	kerneltest.Given(t, state{}, none).When(func(state) ([]kernel.Event, error) { return Register("usr_anna", bad, 0, false) }).ThenError("invalid_manifest")
	kerneltest.Given(t, state{}, none).When(func(state) ([]kernel.Event, error) { return Register("usr_anna", manifest(), MaxExtensions, false) }).ThenError("too_many_extensions")
	// Linking again replaces, even at the limit.
	kerneltest.Given(t, state{}, none).When(func(state) ([]kernel.Event, error) { return Register("usr_anna", manifest(), MaxExtensions, true) }).Then(
		ExtensionRegistered{UserID: "usr_anna", ExtensionID: "acme-standup", Name: "Standup", Version: "0.1.0", Commands: []Command{{
			ID: "standup", Kind: "prompt", Title: "Standup", Effects: "write",
			Args: []Arg{{ID: "channel", Title: "Channel", Type: "string", Required: true}},
		}}})
}

func TestUnlink(t *testing.T) {
	kerneltest.Given(t, state{}, none).When(func(state) ([]kernel.Event, error) { return Unlink("usr_anna", "acme-standup", true) }).Then(ExtensionUnlinked{UserID: "usr_anna", ExtensionID: "acme-standup"})
	kerneltest.Given(t, state{}, none).When(func(state) ([]kernel.Event, error) { return Unlink("usr_anna", "acme-standup", false) }).ThenError("extension_not_found")
}

func run(cmd *Command, r Run) func(state) ([]kernel.Event, error) {
	return func(state) ([]kernel.Event, error) { return Invoke(cmd, r) }
}

func TestInvokeFillsDefaultsAndChecksTheArguments(t *testing.T) {
	base := Run{InvocationID: "cmi_1", UserID: "usr_anna", ExtensionID: "acme-standup", AgentID: "agt_anna", InvokerID: "usr_anna", ThreadID: "msg_1", OwnerTurn: true}
	with := func(args map[string]string) Run { r := base; r.Args = args; return r }
	kerneltest.Given(t, state{}, none).When(run(&standup, with(map[string]string{"channel": "eng"}))).Then(CommandInvoked{
		InvocationID: "cmi_1", UserID: "usr_anna", ExtensionID: "acme-standup", CommandID: "standup", Kind: "prompt", Effects: "write",
		AgentID: "agt_anna", InvokerID: "usr_anna", ThreadID: "msg_1", Args: map[string]string{"channel": "eng", "since": "yesterday"},
	})
	kerneltest.Given(t, state{}, none).When(run(&standup, with(nil))).ThenError("missing_argument")
	kerneltest.Given(t, state{}, none).When(run(&standup, with(map[string]string{"channel": "eng", "since": "tomorrow"}))).ThenError("invalid_argument")
	kerneltest.Given(t, state{}, none).When(run(&standup, with(map[string]string{"channel": "eng", "colour": "red"}))).ThenError("unknown_argument")
	kerneltest.Given(t, state{}, none).When(run(nil, with(nil))).ThenError("command_not_found")
}

func TestAWriteCommandNeedsAnOwnerTurn(t *testing.T) {
	r := Run{InvocationID: "cmi_1", UserID: "usr_anna", AgentID: "agt_anna", InvokerID: "agt_anna", Args: map[string]string{"channel": "eng"}}
	kerneltest.Given(t, state{}, none).When(run(&standup, r)).ThenError("command_write_needs_owner_turn")
	read := standup
	read.Effects = "read"
	kerneltest.Given(t, state{}, none).When(run(&read, r)).Then(CommandInvoked{
		InvocationID: "cmi_1", UserID: "usr_anna", CommandID: "standup", Kind: "prompt", Effects: "read", AgentID: "agt_anna", InvokerID: "agt_anna",
		Args: map[string]string{"channel": "eng", "since": "yesterday"},
	})
}
