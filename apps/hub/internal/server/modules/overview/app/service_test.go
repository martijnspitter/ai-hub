package app

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/overview/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
)

var (
	t0    = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	anna  = auth.Profile{Kind: "user", ID: "usr_anna", Handle: "anna", DisplayName: "Anna"}
	annas = auth.Profile{Kind: "agent", ID: "agt_anna", Handle: "anna/agent", DisplayName: "Anna's agent"}
	bob   = auth.Profile{Kind: "user", ID: "usr_bob", Handle: "bob", DisplayName: "Bob"}
	bobs  = auth.Profile{Kind: "agent", ID: "agt_bob", Handle: "bob/agent", DisplayName: "Bob's agent"}
)

func at(min int) time.Time { return t0.Add(time.Duration(min) * time.Minute) }

func linkCard(t *testing.T, url, state string) cards.Card {
	t.Helper()
	data, err := json.Marshal(cards.LinkV1{Kind: "pull_request", Title: "agent CLI", URL: url, State: state})
	if err != nil {
		t.Fatal(err)
	}
	return cards.Card{Type: "link", Version: 1, Data: data}
}

func TestBothAgentsStatesAreShownAndNothingElseOfTheirSessions(t *testing.T) {
	o := Derive(Input{
		Thread: Thread{ID: "msg_1", State: "open"},
		Agents: []Agent{{Agent: annas, State: "working", Since: at(1)}, {Agent: bobs, State: "waiting", Since: at(2)}},
	}, 20)
	if len(o.Agents) != 2 || o.Agents[0].Agent.ID != annas.ID || o.Agents[1].State != "waiting" {
		t.Fatalf("agents: %+v", o.Agents)
	}
	// Agent has no field for a transcript, a note or a resume id: there is nothing to leak.
}

func TestAnAnsweredAskLeavesWaitingOnAndShowsInTheActivity(t *testing.T) {
	answered := at(5)
	in := Input{Thread: Thread{ID: "msg_1", State: "open"}, Asks: []Ask{{ID: "ask_1", Question: "Merge?", State: "open", AskedBy: annas, AskedFor: []auth.Profile{anna}, CreatedAt: at(1)}}}
	o := Derive(in, 20)
	if len(o.WaitingOn) != 1 || o.WaitingOn[0].Kind != "ask" || o.WaitingOn[0].Who[0].ID != anna.ID {
		t.Fatalf("an open ask waits on its addressee: %+v", o.WaitingOn)
	}
	in.Asks[0].State, in.Asks[0].AnsweredBy, in.Asks[0].AnsweredAt = "answered", &anna, &answered
	o = Derive(in, 20)
	if len(o.WaitingOn) != 0 || len(o.Activity) != 2 || o.Activity[0].Type != EntryAskAnswered || o.Activity[1].Type != EntryAskAsked {
		t.Fatalf("after the answer: %+v / %+v", o.WaitingOn, o.Activity)
	}
}

func TestHandoffsWaitOnWhoHasThem(t *testing.T) {
	o := Derive(Input{
		Thread: Thread{ID: "msg_1", State: "open"},
		Handoffs: []Handoff{
			{ID: "hnd_1", What: "Review", State: "requested", Requester: annas, Agent: bobs, Owner: bob, CreatedAt: at(1), UpdatedAt: at(1)},
			{ID: "hnd_2", What: "Fix", State: "working", Requester: annas, Agent: bobs, Owner: bob, CreatedAt: at(2), UpdatedAt: at(3)},
			{ID: "hnd_3", What: "Old", State: "done", Requester: annas, Agent: bobs, Owner: bob, CreatedAt: at(0), UpdatedAt: at(4)},
		},
	}, 50)
	got := map[string][]string{}
	for _, w := range o.WaitingOn {
		var who []string
		for _, p := range w.Who {
			who = append(who, p.Handle)
		}
		got[w.ID] = who
	}
	want := map[string][]string{"hnd_1": {"bob"}, "hnd_2": {"bob/agent"}}
	if len(got) != len(want) {
		t.Fatalf("waiting on: %v", got)
	}
	for id, who := range want {
		if len(got[id]) != len(who) || len(who) == 1 && got[id][0] != who[0] {
			t.Errorf("%s waits on %v, want %v", id, got[id], who)
		}
	}
	if o.WaitingOn[0].Since.After(o.WaitingOn[len(o.WaitingOn)-1].Since) {
		t.Errorf("oldest first: %+v", o.WaitingOn)
	}
}

func TestAPullRequestWithoutAPreviewIsStateUnknownAndACardGivesItsState(t *testing.T) {
	o := Derive(Input{Thread: Thread{ID: "msg_1", State: "open", Messages: []Message{
		{ID: "msg_1", Author: anna, Body: "see acme/web-app#42 and acme/web-app#9", CreatedAt: at(1)},
		{ID: "msg_2", Author: annas, Mentions: []auth.Profile{bob}, Body: "PR is up", CreatedAt: at(2), Cards: []cards.Card{linkCard(t, "https://github.com/acme/web-app/pull/42", "open")}},
		{ID: "msg_3", Author: annas, Body: "merged", CreatedAt: at(3), Cards: []cards.Card{linkCard(t, "https://github.com/acme/web-app/pull/42", "merged")}},
		{ID: "msg_4", Author: bobs, Body: "deleted acme/web-app#100", CreatedAt: at(4), Deleted: true},
	}}}, 20)
	if len(o.References) != 2 {
		t.Fatalf("references: %+v", o.References)
	}
	if r := o.References[0]; r.Label != "acme/web-app#42" || r.State != "merged" || r.Title != "agent CLI" {
		t.Errorf("the newest card's state wins: %+v", r)
	}
	if r := o.References[1]; r.Label != "acme/web-app#9" || r.State != StateUnknown {
		t.Errorf("a mention has no state: %+v", r)
	}
	var names []string
	for _, p := range o.Participants {
		names = append(names, p.Handle)
	}
	if len(names) != 3 || names[0] != "anna" || names[1] != "anna/agent" || names[2] != "bob" {
		t.Errorf("participants (a deleted message's author doesn't count): %v", names)
	}
	linked := 0
	for _, e := range o.Activity {
		if e.Type == EntryReferenceLinked {
			linked++
		}
	}
	if linked != 2 {
		t.Errorf("each reference is linked once: %+v", o.Activity)
	}
}

func TestTheActivityIsNewestFirstAndCapped(t *testing.T) {
	closed := at(30)
	o := Derive(Input{
		Thread: Thread{ID: "msg_1", State: "closed", ClosedAt: &closed},
		Asks: []Ask{
			{ID: "ask_1", Question: "a", State: "open", AskedBy: anna, CreatedAt: at(1)},
			{ID: "ask_2", Question: "b", State: "open", AskedBy: anna, CreatedAt: at(2)},
		},
	}, 2)
	if len(o.Activity) != 2 || !o.MoreActivity || o.Activity[0].Type != EntryThreadClosed || o.Activity[1].SubjectID != "ask_2" {
		t.Fatalf("activity: %+v more=%v", o.Activity, o.MoreActivity)
	}
}

func TestTheStatusShownFollowsTheFactsAndTheAgentsJudgments(t *testing.T) {
	ask := Ask{ID: "ask_1", Question: "Merge?", State: "open", AskedBy: annas, AskedFor: []auth.Profile{anna}, CreatedAt: at(1)}
	working := []Agent{{Agent: annas, State: "working", Since: at(1)}}
	tests := []struct {
		name   string
		in     Input
		status string
	}{
		{"nothing: idle", Input{Thread: Thread{ID: "msg_1", State: "open"}}, "idle"},
		{"a running turn: running", Input{Thread: Thread{ID: "msg_1", State: "open"}, Agents: working}, "running"},
		{"an open ask: waiting, over running", Input{Thread: Thread{ID: "msg_1", State: "open"}, Agents: working, Asks: []Ask{ask}}, "waiting"},
		{"an agent's blocked wins over running", Input{Thread: Thread{ID: "msg_1", State: "open"}, Agents: working, Stored: domain.Overview{Version: 1, Status: "blocked"}}, "blocked"},
		{"an agent's blocked wins over waiting", Input{Thread: Thread{ID: "msg_1", State: "open"}, Asks: []Ask{ask}, Stored: domain.Overview{Version: 1, Status: "blocked"}}, "blocked"},
		{"a closed thread is done", Input{Thread: Thread{ID: "msg_1", State: "closed"}, Agents: working, Asks: []Ask{ask}}, "done"},
		{"an archived thread is done", Input{Thread: Thread{ID: "msg_1", State: "archived"}}, "done"},
		{"the agent's done", Input{Thread: Thread{ID: "msg_1", State: "open"}, Agents: working, Stored: domain.Overview{Version: 1, Status: "done"}}, "done"},
		{"a stated running is no fact", Input{Thread: Thread{ID: "msg_1", State: "open"}, Stored: domain.Overview{Version: 1, Status: "running"}}, "idle"},
	}
	for _, tc := range tests {
		if got := Derive(tc.in, 20).Summary.Status; got != tc.status {
			t.Errorf("%s: %s, want %s", tc.name, got, tc.status)
		}
	}
}

func TestOverviewUpdatesAreInTheActivity(t *testing.T) {
	o := Derive(Input{
		Thread:   Thread{ID: "msg_1", State: "open"},
		Stored:   domain.Overview{Version: 2, Status: "blocked", Goal: "Ship it"},
		Updates:  []Revision{{Version: 2, At: at(5), Actor: annas, Fields: []string{"status"}, Status: "blocked"}, {Version: 1, At: at(1), Actor: annas, Fields: []string{"goal"}, Goal: "Ship it"}},
		Profiles: map[string]auth.Profile{},
	}, 20)
	if len(o.Activity) != 2 || o.Activity[0].Type != EntryOverviewUpdated || o.Activity[0].State != "blocked" || o.Activity[1].Title != "Ship it" || o.Activity[0].Actor.ID != annas.ID {
		t.Fatalf("activity: %+v", o.Activity)
	}
}
