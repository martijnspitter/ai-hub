package app

import (
	"encoding/json"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
)

func TestTopicsMapEverySourceToABucket(t *testing.T) {
	card, _ := json.Marshal(cards.StatusV1{
		Title: "t", State: "working",
		OpenPoints: []cards.StatusV1OpenPoint{
			{Text: "p1", State: "open"},
			{Text: "p2", State: "in_progress", Owner: &cards.HandoffV1Actor{ID: "agt_anna", Handle: "anna/agent"}},
			{Text: "p3", State: "done"},
			{Text: "p4", State: "stuck"},
		},
		Steps: []cards.StatusV1Step{{Title: "s1", State: "pending"}, {Title: "s2", State: "working"}, {Title: "s3", State: "done"}, {Title: "s4", State: "blocked"}, {Title: "s5", State: "failed"}},
	})
	asks := []Ask{
		{ID: "ask_1", MessageID: "msg_a1", Question: "open?", State: "open", AskedFor: []auth.Profile{bob}},
		{ID: "ask_2", Question: "answered", State: "answered"},
		{ID: "ask_3", Question: "expired", State: "expired"},
		{ID: "ask_4", Question: "cancelled", State: "cancelled"},
	}
	hs := []Handoff{
		{ID: "hnd_1", What: "requested", State: "requested", Owner: bob, Agent: bobs},
		{ID: "hnd_2", What: "accepted", State: "accepted", Owner: bob, Agent: bobs},
		{ID: "hnd_3", What: "working", State: "working", Owner: bob, Agent: bobs},
		{ID: "hnd_4", What: "done", State: "done"},
		{ID: "hnd_5", What: "failed", State: "failed"},
		{ID: "hnd_6", What: "declined", State: "declined"},
	}
	ts := []Task{
		{ID: "tsk_1", Title: "open", State: "open"},
		{ID: "tsk_2", Title: "claimed", State: "claimed", Claimer: &bobs},
		{ID: "tsk_3", Title: "held", State: "held", Claimer: &bobs},
		{ID: "tsk_4", Title: "done", State: "done"},
		{ID: "tsk_5", Title: "failed", State: "failed"},
		{ID: "tsk_6", Title: "cancelled", State: "cancelled"},
	}
	refs := []LinkedItem{
		{Reference: Reference{Label: "a/b#1"}, State: "open", MessageID: "msg_1"},
		{Reference: Reference{Label: "a/b#2"}, State: "draft", MessageID: "msg_1"},
		{Reference: Reference{Label: "a/b#3"}, State: "merged", Title: "x", MessageID: "msg_2"},
		{Reference: Reference{Label: "a/b#4"}, State: "closed", MessageID: "msg_2"},
		{Reference: Reference{Label: "a/b#5"}, State: StateUnknown, MessageID: "msg_3"},
	}
	got := DeriveTopics(&Status{MessageID: "msg_9", Data: card}, asks, hs, ts, refs, []auth.Profile{{Kind: "agent", ID: "agt_anna", Handle: "anna/agent", DisplayName: "Anna's agent"}})
	want := map[string]string{
		"open_point p1": "not_started", "open_point p2": "in_progress", "open_point p3": "done", "open_point p4": "stuck",
		"step s1": "not_started", "step s2": "in_progress", "step s3": "done", "step s4": "stuck", "step s5": "stuck",
		"ask open?": "waiting", "ask answered": "done",
		"handoff requested": "not_started", "handoff accepted": "in_progress", "handoff working": "in_progress", "handoff done": "done", "handoff failed": "stuck",
		"task open": "not_started", "task claimed": "in_progress", "task held": "waiting", "task done": "done", "task failed": "stuck",
		"reference a/b#1": "in_progress", "reference a/b#2": "in_progress", "reference a/b#3 x": "done", "reference a/b#4": "done",
	}
	if len(got.Items) != len(want) {
		t.Fatalf("%d topics, want %d: %+v", len(got.Items), len(want), got.Items)
	}
	for _, it := range got.Items {
		if w := want[it.Kind+" "+it.Title]; w != it.Bucket {
			t.Errorf("%s %q in %q, want %q", it.Kind, it.Title, it.Bucket, w)
		}
	}
	if c := got.Counts; c != (TopicCounts{Total: 25, Done: 7, InProgress: 7, NotStarted: 4, Stuck: 5, Waiting: 2}) {
		t.Errorf("counts: %+v", c)
	}
	if w := got.Items[9]; w.Kind != TopicAsk || len(w.Who) != 1 || w.Who[0].Handle != "bob" || w.ID != "ask_1" || w.MessageID != "msg_a1" {
		t.Errorf("an open ask waits on who it was asked: %+v", w)
	}
	if r := got.Items[len(got.Items)-1]; r.ID != "msg_2" {
		t.Errorf("a reference jumps to its message: %+v", r)
	}
	if first := got.Items[1]; len(first.Who) != 1 || first.Who[0].Kind != "agent" || first.Who[0].DisplayName != "Anna's agent" || first.ID != "msg_9" {
		t.Errorf("owner and jump target of a point: %+v", first)
	}
}

func TestNoSourcesNoTopics(t *testing.T) {
	got := DeriveTopics(nil, nil, nil, nil, nil, nil)
	if got.Items == nil || len(got.Items) != 0 || got.Counts != (TopicCounts{}) {
		t.Errorf("%+v", got)
	}
}

func TestTopicsNeverShowACardsOwnerAsAnIdentity(t *testing.T) {
	card, _ := json.Marshal(cards.StatusV1{Title: "t", State: "working", OpenPoints: []cards.StatusV1OpenPoint{
		{Text: "unknown", State: "open", Owner: &cards.HandoffV1Actor{ID: "usr_x", Handle: "ceo", DisplayName: "The CEO"}},
	}})
	got := DeriveTopics(&Status{MessageID: "msg_9", Data: card}, nil, nil, nil, nil, []auth.Profile{{Kind: "user", ID: "usr_y", Handle: "y"}})
	if len(got.Items) != 1 || len(got.Items[0].Who) != 0 {
		t.Fatalf("an unknown owner has no who: %+v", got.Items)
	}
}
