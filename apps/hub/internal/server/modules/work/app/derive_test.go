package app

import (
	"context"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

var (
	now    = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	cutoff = now.Add(-RecentlyDone)
	anna   = auth.Profile{Kind: "user", ID: "usr_anna", Handle: "anna", DisplayName: "Anna"}
	annas  = auth.Profile{Kind: "agent", ID: "agt_anna", Handle: "anna/agent", DisplayName: "Anna's agent"}
	bob    = auth.Profile{Kind: "user", ID: "usr_bob", Handle: "bob", DisplayName: "Bob"}
	bobs   = auth.Profile{Kind: "agent", ID: "agt_bob", Handle: "bob/agent", DisplayName: "Bob's agent"}
)

func find(t *testing.T, items []Item, id string) Item {
	t.Helper()
	for _, it := range items {
		if it.ID == id {
			return it
		}
	}
	t.Fatalf("no item %s in %+v", id, items)
	return Item{}
}

func TestSessionsAreWorkingWaitingIdleOrDone(t *testing.T) {
	ago := func(d time.Duration) time.Time { return now.Add(-d) }
	items := Derive(anna, annas, []Session{
		{ID: "ses_working", ThreadID: "msg_1", State: "working", Held: true, UpdatedAt: ago(time.Minute)},
		{ID: "ses_waiting", ThreadID: "msg_2", State: "waiting", UpdatedAt: ago(time.Hour)},
		{ID: "ses_idle", ThreadID: "msg_3", State: "idle", UpdatedAt: ago(2 * time.Hour)},
		{ID: "ses_ended", ThreadID: "msg_4", State: "ended", UpdatedAt: ago(3 * time.Hour)},
		{ID: "ses_old", ThreadID: "msg_5", State: "ended", UpdatedAt: ago(48 * time.Hour)},
	}, nil, nil, cutoff)
	if len(items) != 4 {
		t.Fatalf("items: %+v", items)
	}
	for id, want := range map[string]struct {
		section, state string
		stoppable      bool
	}{
		"ses_working": {SectionAgent, StateWorking, true}, // a process holds it: it runs a turn; stopping asks it to stop (#191)
		"ses_waiting": {SectionAgent, StateWaitingOnPerson, true},
		"ses_idle":    {SectionAgent, StateIdle, true},
		"ses_ended":   {SectionDone, StateDone, false},
	} {
		if it := find(t, items, id); it.Section != want.section || it.State != want.state || it.Stoppable != want.stoppable {
			t.Errorf("%s: %+v, want %+v", id, it, want)
		}
	}
	if w := find(t, items, "ses_waiting"); len(w.Who) != 1 || w.Who[0].ID != anna.ID {
		t.Errorf("a waiting session waits on its owner: %+v", w.Who)
	}
}

func TestAsksSplitIntoWhoWaitsOnYouAndWhomYouWaitOn(t *testing.T) {
	items := Derive(anna, annas, nil, []Ask{
		{ID: "ask_forme", ThreadID: "msg_1", Question: "May I merge?", AskedBy: annas, AskedFor: []auth.Profile{anna}, CreatedAt: now.Add(-time.Hour)},
		{ID: "ask_older", ThreadID: "msg_2", Question: "Wake?", AskedBy: bobs, AskedFor: []auth.Profile{anna}, CreatedAt: now.Add(-3 * time.Hour)},
		{ID: "ask_mine", ThreadID: "msg_3", Question: "Which db?", AskedBy: annas, AskedFor: []auth.Profile{bob}, CreatedAt: now.Add(-time.Minute)},
		{ID: "ask_mine", ThreadID: "msg_3", Question: "Which db?", AskedBy: annas, AskedFor: []auth.Profile{bob}, CreatedAt: now.Add(-time.Minute)}, // listed for both
		{ID: "ask_other", ThreadID: "msg_4", Question: "Lunch?", AskedBy: bob, AskedFor: []auth.Profile{bobs}, CreatedAt: now},
	}, nil, cutoff)
	if len(items) != 3 {
		t.Fatalf("items: %+v", items)
	}
	// Those who wait longest on you come first.
	if items[0].ID != "ask_mine" || items[1].ID != "ask_older" || items[2].ID != "ask_forme" {
		t.Fatalf("order: %s %s %s", items[0].ID, items[1].ID, items[2].ID)
	}
	if it := find(t, items, "ask_mine"); it.Section != SectionWaitingOn || it.State != StateWaitingOnPerson || it.Who[0].ID != bob.ID || it.AskID != "ask_mine" {
		t.Errorf("an ask you wait on: %+v", it)
	}
	if it := find(t, items, "ask_forme"); it.Section != SectionWaitingForMe || it.Who[0].ID != annas.ID {
		t.Errorf("an ask that waits on you: %+v", it)
	}
}

func TestHandoffsShowOnlyWhereTheyAreNotAlreadyAnAskOrASession(t *testing.T) {
	h := func(id, state string, requester, agent, owner auth.Profile, updated time.Time) Handoff {
		return Handoff{ID: id, ThreadID: "msg_" + id, What: "Fix the test", State: state, AskID: "ask_" + id, Requester: requester, Agent: agent, Owner: owner, UpdatedAt: updated}
	}
	items := Derive(anna, annas, nil,
		[]Ask{{ID: "ask_toanna", ThreadID: "msg_x", Question: "Accept?", AskedBy: bobs, AskedFor: []auth.Profile{anna}, CreatedAt: now}},
		[]Handoff{
			h("asked", "requested", annas, bobs, bob, now),           // you wait for Bob to accept
			h("toanna", "requested", bob, annas, anna, now),          // its approval card is the ask for you
			h("bobs", "working", annas, bobs, bob, now),              // you wait on Bob's agent
			h("mine", "working", bob, annas, anna, now),              // your agent's own session shows it
			h("done", "done", annas, bobs, bob, now.Add(-time.Hour)), // recently done
			h("failed", "failed", annas, bobs, bob, now.Add(-time.Hour)),
			h("declined", "declined", annas, bobs, bob, now.Add(-time.Hour)),
			h("stale", "done", annas, bobs, bob, now.Add(-48*time.Hour)),
		}, cutoff)
	want := map[string][2]string{
		"asked": {SectionWaitingOn, StateWaitingOnPerson}, "bobs": {SectionWaitingOn, StateWaitingOnAgent},
		"done": {SectionDone, StateDone}, "failed": {SectionDone, StateFailed}, "declined": {SectionDone, StateFailed},
		"ask_toanna": {SectionWaitingForMe, StateWaitingOnPerson},
	}
	if len(items) != len(want) {
		t.Fatalf("items: %+v", items)
	}
	for id, w := range want {
		if it := find(t, items, id); it.Section != w[0] || it.State != w[1] {
			t.Errorf("%s: %+v, want %v", id, it, w)
		}
	}
	if it := find(t, items, "asked"); it.Who[0].ID != bob.ID {
		t.Errorf("a requested handoff waits on its owner: %+v", it.Who)
	}
}

func TestSubAgentSessionsInSwarmChannelsAreLeftOut(t *testing.T) {
	svc := New(Sources{
		Unit: func(context.Context, string) (auth.Profile, auth.Profile, error) { return anna, annas, nil },
		Sessions: func(context.Context, auth.Profile, time.Time) ([]Session, error) {
			return []Session{
				{ID: "ses_lead", ThreadID: "msg_1", State: "working", UpdatedAt: now},
				{ID: "ses_sub", ThreadID: "msg_2", State: "working", UpdatedAt: now},
			}, nil
		},
		Asks:     func(context.Context, auth.Profile, auth.Profile) ([]Ask, error) { return nil, nil },
		Handoffs: func(context.Context, auth.Profile, auth.Profile) ([]Handoff, error) { return nil, nil },
		Threads: func(context.Context, []string) (map[string]Thread, error) {
			return map[string]Thread{
				"msg_1": {Title: "Fix it", ChannelID: "spc_1", ChannelName: "dev"},
				"msg_2": {Title: "sub-agent 1: port the tests", ChannelID: "spc_2", Swarm: true},
			}, nil
		},
	}, func() time.Time { return now })
	o, err := svc.Status(context.Background(), auth.Actor{ID: anna.ID, Kind: auth.KindUser})
	if err != nil || len(o.Items) != 1 || o.Items[0].ID != "ses_lead" || o.Items[0].Title != "Fix it" || o.Items[0].ChannelName != "dev" {
		t.Fatalf("overview: %+v %v", o, err)
	}
}
