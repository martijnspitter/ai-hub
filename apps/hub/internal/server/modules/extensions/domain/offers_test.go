package domain

import (
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

func oncall() extmanifest.Manifest {
	return extmanifest.Manifest{ID: "acme-oncall", Name: "On-call", Version: "1.2.0", Commands: []extmanifest.Command{{
		Kind: "prompt", ID: "handover", Title: "Handover", Effects: "read", Prompt: "prompts/handover.md",
		Args: []extmanifest.Arg{{ID: "since", Title: "Since", Type: "string"}},
	}}}
}

var oncallPrompts = map[string]string{"handover": "Write the handover since {{arg.since}}."}

func offer(m extmanifest.Manifest, prompts map[string]string, s OfferState) func(state) ([]kernel.Event, error) {
	return func(state) ([]kernel.Event, error) { return Offer(m, prompts, s) }
}

func TestAnOfferHoldsTheCatalogAndThePrompts(t *testing.T) {
	kerneltest.Given(t, state{}, none).When(offer(oncall(), oncallPrompts, OfferState{})).Then(ExtensionOffered{
		ExtensionID: "acme-oncall", Name: "On-call", Version: "1.2.0", Commands: []OfferedCommand{{
			ID: "handover", Kind: "prompt", Title: "Handover", Effects: "read",
			Args: []Arg{{ID: "since", Title: "Since", Type: "string"}}, Prompt: "Write the handover since {{arg.since}}.",
		}},
	})
}

// The rules of a hub extension, and the ones of an offer: prompt commands that only read, not the default set's id.
func TestAnOfferIsAPromptExtensionThatOnlyReads(t *testing.T) {
	script := oncall()
	script.Commands[0].Kind = extmanifest.KindScript
	write := oncall()
	write.Commands[0].Effects = extmanifest.EffectsWrite
	hub := oncall()
	hub.ID = HubExtensionID
	bad := oncall()
	bad.Version = "soon"
	for name, tc := range map[string]struct {
		m       extmanifest.Manifest
		prompts map[string]string
	}{
		"a script command":     {script, oncallPrompts},
		"a write command":      {write, oncallPrompts},
		"the default set's id": {hub, oncallPrompts},
		"a bad manifest":       {bad, oncallPrompts},
		"no prompt":            {oncall(), map[string]string{}},
		"a prompt too long":    {oncall(), map[string]string{"handover": strings.Repeat("a", MaxHubPromptBytes+1)}},
		"a prompt not UTF-8":   {oncall(), map[string]string{"handover": "\xff"}},
	} {
		t.Run(name, func(t *testing.T) {
			kerneltest.Given(t, state{}, none).When(offer(tc.m, tc.prompts, OfferState{})).ThenError("invalid_manifest")
		})
	}
}

func TestAnOfferNeedsAVersionNewerThanAnyOfferedUnderItsID(t *testing.T) {
	for _, highest := range []string{"1.2.0", "1.3.0", "v2.0.0"} {
		kerneltest.Given(t, state{}, none).When(offer(oncall(), oncallPrompts, OfferState{Offered: 1, Current: highest, Highest: highest})).
			ThenError("extension_version_not_newer")
	}
	// Also after a withdrawal: the id offers nothing now, but 1.2.0 was offered.
	kerneltest.Given(t, state{}, none).When(offer(oncall(), oncallPrompts, OfferState{Highest: "1.2.0"})).ThenError("extension_version_not_newer")
	got, err := Offer(oncall(), oncallPrompts, OfferState{Offered: 1, Current: "1.2.0-rc.1", Highest: "1.2.0-rc.1"})
	if err != nil || len(got) != 1 {
		t.Fatalf("a release after its pre-release: %v %v", got, err)
	}
}

func TestAHubOffersAtMostTwentyExtensionsAndANewerVersionReplaces(t *testing.T) {
	kerneltest.Given(t, state{}, none).When(offer(oncall(), oncallPrompts, OfferState{Offered: MaxOfferedExtensions})).ThenError("too_many_hub_extensions")
	got, err := Offer(oncall(), oncallPrompts, OfferState{Offered: MaxOfferedExtensions, Current: "1.1.0", Highest: "1.1.0"})
	if err != nil || len(got) != 1 {
		t.Fatalf("a newer version of an offered id, at the limit: %v %v", got, err)
	}
}

func TestWithdraw(t *testing.T) {
	withdraw := func(id, current string) func(state) ([]kernel.Event, error) {
		return func(state) ([]kernel.Event, error) { return Withdraw(id, current) }
	}
	kerneltest.Given(t, state{}, none).When(withdraw("acme-oncall", "1.2.0")).Then(ExtensionWithdrawn{ExtensionID: "acme-oncall", Version: "1.2.0"})
	kerneltest.Given(t, state{}, none).When(withdraw("acme-oncall", "")).ThenError("hub_extension_not_found")
	kerneltest.Given(t, state{}, none).When(withdraw(HubExtensionID, "1.0.0")).ThenError("default_extension")
}

// Any of the hub's commands has a switch, the default set's included; setting the state it has changes nothing.
func TestAnAdminTurnsAHubCommandOffAndOn(t *testing.T) {
	gate := &Command{ID: "gate", Kind: "prompt", Effects: "read"}
	set := func(cmd *Command, off, enabled bool) func(state) ([]kernel.Event, error) {
		return func(state) ([]kernel.Event, error) { return SetEnabled(HubExtensionID, cmd, off, enabled) }
	}
	kerneltest.Given(t, state{}, none).When(set(gate, false, false)).Then(CommandTurnedOff{ExtensionID: HubExtensionID, CommandID: "gate"})
	kerneltest.Given(t, state{}, none).When(set(gate, true, true)).Then(CommandTurnedOn{ExtensionID: HubExtensionID, CommandID: "gate"})
	kerneltest.Given(t, state{}, none).When(set(gate, true, false)).Then()
	kerneltest.Given(t, state{}, none).When(set(gate, false, true)).Then()
	kerneltest.Given(t, state{}, none).When(set(nil, false, false)).ThenError("command_not_found")
}

func TestACommandTurnedOffDoesntRun(t *testing.T) {
	read := Command{ID: "handover", Kind: "prompt", Effects: "read"}
	r := Run{InvocationID: "cmi_1", UserID: "usr_anna", ExtensionID: "acme-oncall", AgentID: "agt_anna", InvokerID: "usr_anna", Source: SourceHub, ExtensionVersion: "1.2.0", TurnedOff: true}
	kerneltest.Given(t, state{}, none).When(run(&read, r)).ThenError("command_turned_off")
}

// What changed between run and start ends a queued invocation of a hub command, with the reason: its agent would follow words the
// hub no longer offers.
func TestAnOfferedCommandsInvocationEndsAtStartWhenItsExtensionChanged(t *testing.T) {
	inv := Invocation{ID: "cmi_1", ExtensionID: "acme-oncall", AgentID: "agt_anna", ThreadID: "msg_1", State: StateQueued, Source: SourceHub, ExtensionVersion: "1.2.0"}
	started := CommandStarted{InvocationID: "cmi_1", AgentID: "agt_anna", RunnerID: "run_1", ThreadID: "msg_1"}
	failed := func(reason string) CommandFinished {
		return CommandFinished{InvocationID: "cmi_1", AgentID: "agt_anna", State: StateFailed, Reason: reason, ThreadID: "msg_1"}
	}
	start := func(i Invocation, now HubNow) func(state) ([]kernel.Event, error) {
		return func(state) ([]kernel.Event, error) { return Start(i, "run_1", now) }
	}
	kerneltest.Given(t, state{}, none).When(start(inv, HubNow{Version: "1.2.0"})).Then(started)
	kerneltest.Given(t, state{}, none).When(start(inv, HubNow{Version: "1.3.0"})).Then(started, failed(ReasonOfferedVersionChanged))
	kerneltest.Given(t, state{}, none).When(start(inv, HubNow{})).Then(started, failed(ReasonExtensionWithdrawn))
	kerneltest.Given(t, state{}, none).When(start(inv, HubNow{Version: "1.2.0", Off: true})).Then(started, failed(ReasonCommandTurnedOff))
	// The default set's command, turned off.
	def := inv
	def.ExtensionID = HubExtensionID
	kerneltest.Given(t, state{}, none).When(start(def, HubNow{Version: "1.2.0", Off: true})).Then(started, failed(ReasonCommandTurnedOff))
	// A linked command has no switch and no version on the hub.
	linked := inv
	linked.Source, linked.ExtensionVersion = "", ""
	kerneltest.Given(t, state{}, none).When(start(linked, HubNow{})).Then(started)
}

// Linking an id the hub offers is allowed, at any time: your own wins (ADR-0038 amendment 1, point 4). Only `hub` is refused.
func TestYouLinkAnIDTheHubOffers(t *testing.T) {
	m := manifest()
	m.ID = "acme-oncall"
	want := ExtensionRegistered{UserID: "usr_anna", ExtensionID: "acme-oncall", Name: m.Name, Version: m.Version}
	for _, c := range m.Commands {
		want.Commands = append(want.Commands, toDomainCommand(c))
	}
	kerneltest.Given(t, state{}, none).When(func(state) ([]kernel.Event, error) { return Register("usr_anna", m, 0, false) }).Then(want)
}

func TestNewerVersion(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"1.0.1", "1.0.0", true},
		{"1.1.0", "1.0.9", true},
		{"2.0.0", "1.9.9", true},
		{"v1.0.1", "1.0.0", true},
		{"1.0.0", "1.0.0", false},
		{"1.0.0", "v1.0.0", false},
		{"0.9.0", "1.0.0", false},
		{"1.10.0", "1.9.0", true},
		{"1.0.0", "1.0.0-rc.1", true},
		{"1.0.0-rc.1", "1.0.0", false},
		{"1.0.0-rc.2", "1.0.0-rc.1", true},
		{"1.0.0-rc.10", "1.0.0-rc.9", true},
		{"1.0.0-beta", "1.0.0-alpha", true},
		{"1.0.0-alpha.1", "1.0.0-alpha", true},
		{"1.0.0-alpha", "1.0.0-1", true},
		{"soon", "1.0.0", false},
		{"1.0.0", "soon", false},
	} {
		if got := NewerVersion(c.a, c.b); got != c.want {
			t.Errorf("NewerVersion(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
