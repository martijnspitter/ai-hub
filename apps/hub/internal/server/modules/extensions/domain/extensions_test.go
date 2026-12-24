package domain

import (
	"errors"
	"strings"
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
	kerneltest.Given(t, state{}, none).When(func(state) ([]kernel.Event, error) {
		return Register("usr_anna", manifest(), MaxExtensions, false)
	}).ThenError("too_many_extensions")
	// Linking again replaces, even at the limit.
	kerneltest.Given(t, state{}, none).When(func(state) ([]kernel.Event, error) {
		return Register("usr_anna", manifest(), MaxExtensions, true)
	}).Then(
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

func TestAnArgumentRefusalNamesItsField(t *testing.T) {
	for name, c := range map[string]struct {
		args                map[string]string
		field, code, detail string
	}{
		"missing":      {nil, "/args/channel", "missing_argument", "required"},
		"not a choice": {map[string]string{"channel": "eng", "since": "tomorrow"}, "/args/since", "invalid_argument", `"tomorrow" is not one of: yesterday, monday`},
		"unknown":      {map[string]string{"channel": "eng", "a/b~c": "red"}, "/args/a~1b~0c", "unknown_argument", "not an argument of standup"},
	} {
		_, err := CheckArgs(standup, c.args)
		var ke *kernel.Error
		if !errors.As(err, &ke) || len(ke.Fields) != 1 {
			t.Fatalf("%s: want one field error, got %v", name, err)
		}
		if got, want := ke.Fields[0], (kernel.FieldError{Field: c.field, Code: c.code, Detail: c.detail}); got != want {
			t.Fatalf("%s: got %+v, want %+v", name, got, want)
		}
	}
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

func TestStartTakesOnlyAQueuedInvocation(t *testing.T) {
	inv := Invocation{ID: "cmi_1", AgentID: "agt_anna", ThreadID: "msg_1", State: StateQueued}
	start := func(i Invocation) func(state) ([]kernel.Event, error) {
		return func(state) ([]kernel.Event, error) { return Start(i, "run_1", HubNow{Version: "1.0.0"}) }
	}
	kerneltest.Given(t, state{}, none).When(start(inv)).Then(CommandStarted{InvocationID: "cmi_1", AgentID: "agt_anna", RunnerID: "run_1", ThreadID: "msg_1"})
	for _, taken := range []string{StateRunning, StateDone, StateFailed} {
		inv.State = taken
		kerneltest.Given(t, state{}, none).When(start(inv)).ThenError("invocation_taken")
	}
}

func TestFinishEndsARunningInvocation(t *testing.T) {
	inv := Invocation{ID: "cmi_1", AgentID: "agt_anna", ThreadID: "msg_1", State: StateRunning}
	finish := func(i Invocation, to, reason string) func(state) ([]kernel.Event, error) {
		return func(state) ([]kernel.Event, error) { return Finish(i, "", to, reason) }
	}
	kerneltest.Given(t, state{}, none).When(finish(inv, StateDone, "ignored")).Then(CommandFinished{InvocationID: "cmi_1", AgentID: "agt_anna", State: StateDone, ThreadID: "msg_1"})
	kerneltest.Given(t, state{}, none).When(finish(inv, StateFailed, "the prompt file is missing")).Then(
		CommandFinished{InvocationID: "cmi_1", AgentID: "agt_anna", State: StateFailed, Reason: "the prompt file is missing", ThreadID: "msg_1"})
	kerneltest.Given(t, state{}, none).When(finish(inv, "stopped", "")).ThenError("invalid_finish_state")
	// A queued one is taken first; reporting the state it already has changes nothing.
	queued, done := inv, inv
	queued.State, done.State = StateQueued, StateDone
	kerneltest.Given(t, state{}, none).When(finish(queued, StateDone, "")).ThenError("invocation_not_running")
	kerneltest.Given(t, state{}, none).When(finish(done, StateDone, "")).Then()
	kerneltest.Given(t, state{}, none).When(finish(done, StateFailed, "late")).ThenError("invocation_not_running")
}

// Only the runner that took an invocation ends it (#848): a daemon that starts again ends its own runs, never another machine's.
func TestOnlyTheRunnerThatTookAnInvocationEndsIt(t *testing.T) {
	taken := Invocation{ID: "cmi_1", AgentID: "agt_anna", ThreadID: "msg_1", State: StateRunning, RunnerID: "run_1"}
	finish := func(i Invocation, runner string) func(state) ([]kernel.Event, error) {
		return func(state) ([]kernel.Event, error) {
			return Finish(i, runner, StateFailed, "the daemon stopped during the run; run it again")
		}
	}
	ended := CommandFinished{InvocationID: "cmi_1", AgentID: "agt_anna", State: StateFailed, Reason: "the daemon stopped during the run; run it again", ThreadID: "msg_1"}
	kerneltest.Given(t, state{}, none).When(finish(taken, "run_1")).Then(ended)
	kerneltest.Given(t, state{}, none).When(finish(taken, "run_2")).ThenError("invocation_of_another_runner")
	kerneltest.Given(t, state{}, none).When(finish(taken, "")).ThenError("invocation_of_another_runner")
	// Taken with a token of no runner: the agent's daemon ends it, whichever token it has now.
	loose := taken
	loose.RunnerID = ""
	kerneltest.Given(t, state{}, none).When(finish(loose, "run_2")).Then(ended)
}

// A removed runner never comes back to end what it took, so the hub ends it (#877): its own running runs, and nothing else.
func TestTheRunsOfARemovedRunnerEndFailed(t *testing.T) {
	taken := Invocation{ID: "cmi_1", AgentID: "agt_anna", ThreadID: "msg_1", State: StateRunning, RunnerID: "run_1"}
	removed := func(i Invocation, runner string) func(state) ([]kernel.Event, error) {
		return func(state) ([]kernel.Event, error) { return EndOfRemovedRunner(i, runner) }
	}
	kerneltest.Given(t, state{}, none).When(removed(taken, "run_1")).Then(
		CommandFinished{InvocationID: "cmi_1", AgentID: "agt_anna", State: StateFailed, Reason: ReasonRunnerRemoved, ThreadID: "msg_1"})
	// Another runner's run, one taken with no runner, a queued one and one that ended are left as they are.
	kerneltest.Given(t, state{}, none).When(removed(taken, "run_2")).Then()
	loose, queued, done, failed := taken, taken, taken, taken
	loose.RunnerID, queued.State, queued.RunnerID, done.State, failed.State = "", StateQueued, "", StateDone, StateFailed
	for _, i := range []Invocation{loose, queued, done, failed} {
		kerneltest.Given(t, state{}, none).When(removed(i, "run_1")).Then()
	}
	kerneltest.Given(t, state{}, none).When(removed(loose, "")).Then()
}

// A removed runner takes nothing more: the request was authorized before the removal committed (#877).
func TestARemovedRunnerTakesNoInvocation(t *testing.T) {
	takes := func(removed bool) func(state) ([]kernel.Event, error) {
		return func(state) ([]kernel.Event, error) { return nil, CheckTaker(removed) }
	}
	kerneltest.Given(t, state{}, none).When(takes(false)).Then()
	kerneltest.Given(t, state{}, none).When(takes(true)).ThenError("runner_removed")
}

func TestNobodyLinksAnExtensionUnderTheHubsOwnID(t *testing.T) {
	m := manifest()
	m.ID = HubExtensionID
	kerneltest.Given(t, state{}, none).When(func(state) ([]kernel.Event, error) { return Register("usr_anna", m, 0, false) }).ThenError("invalid_manifest")
}

func TestAHubCommandsInvocationRecordsItsSourceAndVersion(t *testing.T) {
	read := standup
	read.Effects = "read"
	r := Run{
		InvocationID: "cmi_1", UserID: "usr_anna", ExtensionID: HubExtensionID, AgentID: "agt_anna", InvokerID: "usr_anna", ThreadID: "msg_1",
		Args: map[string]string{"channel": "eng"}, Source: SourceHub, ExtensionVersion: "1.0.0",
	}
	kerneltest.Given(t, state{}, none).When(run(&read, r)).Then(CommandInvoked{
		InvocationID: "cmi_1", UserID: "usr_anna", ExtensionID: HubExtensionID, CommandID: "standup", Kind: "prompt", Effects: "read",
		AgentID: "agt_anna", InvokerID: "usr_anna", ThreadID: "msg_1", Args: map[string]string{"channel": "eng", "since": "yesterday"},
		Source: SourceHub, ExtensionVersion: "1.0.0",
	})
}

// An upgrade between run and start: the hub holds other words than the invoker chose, so the invocation ends instead of running them.
func TestAHubCommandRecordedAgainstAnotherVersionEndsAtStart(t *testing.T) {
	inv := Invocation{ID: "cmi_1", ExtensionID: HubExtensionID, AgentID: "agt_anna", ThreadID: "msg_1", State: StateQueued, Source: SourceHub, ExtensionVersion: "1.0.0"}
	start := func(hubVersion string) func(state) ([]kernel.Event, error) {
		return func(state) ([]kernel.Event, error) { return Start(inv, "run_1", HubNow{Version: hubVersion}) }
	}
	started := CommandStarted{InvocationID: "cmi_1", AgentID: "agt_anna", RunnerID: "run_1", ThreadID: "msg_1"}
	kerneltest.Given(t, state{}, none).When(start("1.0.0")).Then(started)
	kerneltest.Given(t, state{}, none).When(start("1.1.0")).Then(started,
		CommandFinished{InvocationID: "cmi_1", AgentID: "agt_anna", State: StateFailed, Reason: ReasonHubVersionChanged, ThreadID: "msg_1"})
}

func hubManifest() extmanifest.Manifest {
	return extmanifest.Manifest{ID: HubExtensionID, Name: "Hub", Version: "1.0.0", Commands: []extmanifest.Command{
		{Kind: "prompt", ID: "summarize", Title: "Summarize", Effects: "read", Prompt: "prompts/summarize.md"},
	}}
}

func TestAHubExtensionHoldsAPromptForEachPromptCommand(t *testing.T) {
	h, err := NewHubExtension(hubManifest(), map[string]string{"summarize": "Summarize {{thread}}."})
	if err != nil || h.Version != "1.0.0" || h.Command("summarize") == nil || h.Command("gate") != nil || h.Prompts["summarize"] != "Summarize {{thread}}." {
		t.Fatalf("NewHubExtension: %+v %v", h, err)
	}
	script := hubManifest()
	script.Commands[0].Kind = extmanifest.KindScript
	other := hubManifest()
	other.ID = "acme"
	for name, tc := range map[string]struct {
		m       extmanifest.Manifest
		prompts map[string]string
	}{
		"no prompt":      {hubManifest(), map[string]string{}},
		"too long":       {hubManifest(), map[string]string{"summarize": strings.Repeat("a", MaxHubPromptBytes+1)}},
		"not UTF-8":      {hubManifest(), map[string]string{"summarize": "\xff"}},
		"script command": {script, map[string]string{"summarize": "x"}},
		"another id":     {other, map[string]string{"summarize": "x"}},
	} {
		if _, err := NewHubExtension(tc.m, tc.prompts); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
