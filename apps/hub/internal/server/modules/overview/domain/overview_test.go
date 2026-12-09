package domain

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

func apply(o Overview, ev kernel.Event) Overview { return Apply(o, ev.(OverviewUpdated)) }

func str(s string) *string { return &s }

func update(c Change, ifMatch int) func(Overview) ([]kernel.Event, error) {
	return func(o Overview) ([]kernel.Event, error) { return Update(o, "msg_1", c, ifMatch, "agt_anna") }
}

func TestAnAgentSetsTheFieldsItPasses(t *testing.T) {
	t.Parallel()
	kerneltest.Given(t, Overview{}, apply).
		When(update(Change{Status: str("blocked"), Goal: str("Ship the Overview")}, 0)).
		Then(OverviewUpdated{ThreadID: "msg_1", Version: 1, UpdatedBy: "agt_anna", Status: str("blocked"), Goal: str("Ship the Overview")})
}

func TestAnUpdateThatChangesNothingRecordsNothing(t *testing.T) {
	t.Parallel()
	first := OverviewUpdated{ThreadID: "msg_1", Version: 1, UpdatedBy: "agt_anna", Goal: str("Ship it")}
	kerneltest.Given(t, Overview{}, apply, first).When(update(Change{Goal: str("Ship it")}, 1)).Then()
}

func TestIfMatchMustBeTheCurrentVersion(t *testing.T) {
	t.Parallel()
	first := OverviewUpdated{ThreadID: "msg_1", Version: 1, UpdatedBy: "agt_anna", Goal: str("Ship it")}
	kerneltest.Given(t, Overview{}, apply, first).When(update(Change{Goal: str("Other")}, 0)).ThenError("overview_version_mismatch")
}

func TestInvalidFieldsAndEmptyUpdatesAreRefused(t *testing.T) {
	t.Parallel()
	bad := []Change{
		{},
		{Status: str("failed")},
		{OpenPoints: &[]OpenPoint{{Text: "x", State: "nope"}}},
		{Decisions: &[]Decision{{Text: ""}}},
		{Goal: str("a\x1bb")},
	}
	for _, c := range bad {
		if _, err := Update(Overview{}, "msg_1", c, 0, "agt_anna"); err == nil {
			t.Errorf("%+v: no error", c)
		}
	}
}

func TestEffectiveStatusPrecedence(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name             string
		agent, thread    string
		waiting, running bool
		want             string
	}{
		{"closed is done", StatusRunning, "closed", true, true, StatusDone},
		{"archived is done", StatusIdle, "archived", false, false, StatusDone},
		{"the agent's done", StatusDone, "open", true, true, StatusDone},
		{"an agent's blocked wins over running", StatusBlocked, "open", false, true, StatusBlocked},
		{"blocked wins over waiting", StatusBlocked, "open", true, false, StatusBlocked},
		{"an open ask is waiting", StatusIdle, "open", true, true, StatusWaiting},
		{"a running turn is running", StatusIdle, "open", false, true, StatusRunning},
		{"else idle", StatusRunning, "open", false, false, StatusIdle},
	}
	for _, tc := range tests {
		if got := EffectiveStatus(tc.agent, tc.thread, tc.waiting, tc.running); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestALegacyStatusCardIsAnUpdate(t *testing.T) {
	t.Parallel()
	card := cards.StatusV1{Title: "#87 edit", State: "working", Goal: "Edit messages", Steps: []cards.StatusV1Step{{Title: "CLI", State: "done"}}}
	evs := Legacy(Overview{}, "msg_1", card, "agt_anna")
	if len(evs) != 1 {
		t.Fatalf("events: %v", evs)
	}
	ev := evs[0].(OverviewUpdated)
	if ev.Version != 1 || ev.Goal == nil || *ev.Goal != "Edit messages" || len(*ev.Steps) != 1 || ev.Status == nil || *ev.Status != StatusRunning {
		t.Fatalf("%+v", ev)
	}
	if again := Legacy(Apply(Overview{}, ev), "msg_1", card, "agt_anna"); len(again) != 0 {
		t.Fatalf("the same card again records nothing: %v", again)
	}
}
