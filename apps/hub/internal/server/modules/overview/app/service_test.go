package app

import (
	"encoding/json"
	"strings"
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

func TestTheSubAgentsOfSwarmsLedFromTheThreadAreShownWithTheirLeadAndState(t *testing.T) {
	o := Derive(Input{
		Thread:    Thread{ID: "msg_1", State: "open"},
		SubAgents: []LedSubAgent{{AgentID: annas.ID, SwarmID: "swm_1", Number: 1, State: "running", Since: at(1)}, {AgentID: annas.ID, SwarmID: "swm_1", Number: 2, State: "done", Since: at(2)}},
		Profiles:  map[string]auth.Profile{annas.ID: annas},
	}, 20)
	if len(o.SubAgents) != 2 || o.SubAgents[0].Agent.Handle != annas.Handle || o.SubAgents[0].State != "running" || o.SubAgents[1].Number != 2 || o.SubAgents[1].State != "done" {
		t.Fatalf("sub-agents: %+v", o.SubAgents)
	}
	// SubAgent has no field for a brief, a brief thread or the swarm channel: there is nothing to leak.
	if o = Derive(Input{Thread: Thread{ID: "msg_1", State: "open"}}, 20); o.SubAgents == nil || len(o.SubAgents) != 0 {
		t.Fatalf("no swarm led from the thread: %+v", o.SubAgents)
	}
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

func TestLiveStateBeatsACardAndABranchLinksItsPullRequest(t *testing.T) {
	refs := []LinkedItem{
		{Reference: Reference{Key: "acme/web-app#1", Repo: "acme/web-app", Number: 1, Label: "acme/web-app#1", Kind: KindEither}, State: StateUnknown, LinkedBy: LinkedByMessage},
		{Reference: Reference{Key: "acme/web-app#2", Repo: "acme/web-app", Number: 2, Label: "acme/web-app#2", Kind: KindPullRequest}, State: "open", Title: "typed by hand", LinkedBy: LinkedByMessage},
		{Reference: Reference{Key: "acme/web-app#3", Repo: "acme/web-app", Number: 3, Label: "acme/web-app#3", Kind: KindEither}, State: StateUnknown, LinkedBy: LinkedByMessage},
	}
	live := []LiveItem{
		{Key: "acme/web-app#1", Kind: "issue", State: "closed", Title: "Crash", Author: "anna"},
		{Key: "acme/web-app#2", Kind: "pull_request", State: "merged", Fetched: true},
		{Key: "acme/web-app#55", Repo: "acme/web-app", Number: 55, Kind: "pull_request", State: "draft", URL: "https://github.com/acme/web-app/pull/55", ViaBranch: true},
	}
	got := withLiveState(refs, live)
	if len(got) != 4 {
		t.Fatalf("%d references: %+v", len(got), got)
	}
	if g := got[0]; g.State != "closed" || g.Kind != "issue" || g.Title != "Crash" || g.Source != SourceWebhook || g.Author != "anna" {
		t.Errorf("a live item: %+v", g)
	}
	if g := got[1]; g.State != "merged" || g.Title != "typed by hand" || g.Source != SourceFetch {
		t.Errorf("live state beats the card's, the title stays: %+v", g)
	}
	if g := got[2]; g.State != StateUnknown || g.Source != "" {
		t.Errorf("an item the connection doesn't know stays unknown: %+v", g)
	}
	if g := got[3]; g.Label != "acme/web-app#55" || g.State != "draft" || g.LinkedBy != LinkedByBranch || g.MessageID != "" {
		t.Errorf("the branch's pull request: %+v", g)
	}
	// A card's state keeps its source when the connection knows nothing.
	if g := withLiveState(refs[1:2], nil)[0]; g.Source != SourceCard {
		t.Errorf("a card's state: %+v", g)
	}
}

// Commits (#850): a commit named by its GitHub URL is a reference of kind commit, with no state; once the hub opened its diff it has the
// commit's first line and the artifact.

const fullSHA = "4e1c9d2a7b8f0123456789abcdef0123456789ab"

func TestACommitNamedByItsURLIsAReferenceWithoutAStateOrANumber(t *testing.T) {
	o := Derive(Input{Thread: Thread{ID: "msg_1", State: "open", Repo: "github.com/acme/web-app", Messages: []Message{
		{ID: "msg_1", Author: anna, Body: "fixed in https://github.com/acme/web-app/commit/4E1C9D2 and acme/web-app#42", CreatedAt: at(1)},
		{ID: "msg_2", Author: annas, Body: "the same, in full: https://github.com/acme/web-app/commit/" + fullSHA + " and the PR's own https://github.com/acme/web-app/pull/42/commits/bbbbbbb", CreatedAt: at(2)},
		{ID: "msg_3", Author: bob, Body: "a bare sha 1234567 and `https://github.com/acme/web-app/commit/ccccccc` are no references", CreatedAt: at(3)},
		{ID: "msg_4", Author: bob, Body: "gone https://github.com/acme/web-app/commit/ddddddd", CreatedAt: at(4), Deleted: true},
	}}}, 20)
	var labels []string
	for _, r := range o.References {
		labels = append(labels, r.Label)
	}
	if len(o.References) != 3 || labels[0] != "acme/web-app#42" || labels[1] != "acme/web-app@4e1c9d2" || labels[2] != "acme/web-app@bbbbbbb" {
		t.Fatalf("references (one commit written short and in full is one; in a message the commits follow the pull requests and issues): %v", labels)
	}
	c := o.References[1]
	if c.Kind != KindCommit || c.Number != 0 || c.State != StateUnknown || c.Source != "" || c.SHA != "4e1c9d2" || c.MessageID != "msg_1" || c.LinkedBy != LinkedByMessage ||
		c.URL != "https://github.com/acme/web-app/commit/4e1c9d2" || c.Title != "" || c.DiffArtifactID != "" {
		t.Errorf("a commit: %+v", c)
	}
	for _, topic := range o.Topics.Items {
		if topic.Kind == TopicReference && strings.Contains(topic.Title, "@") {
			t.Errorf("a commit has no state to count: %+v", topic)
		}
	}
	linked := 0
	for _, e := range o.Activity {
		if e.Type == EntryReferenceLinked {
			linked++
		}
	}
	if linked != 3 {
		t.Errorf("each reference is linked once: %+v", o.Activity)
	}
	if keys := referenceKeys(Thread{Messages: []Message{{ID: "msg_1", Body: "https://github.com/acme/web-app/commit/4e1c9d2 acme/web-app#42"}}}); len(keys) != 1 || keys[0] != "acme/web-app#42" {
		t.Errorf("the connection is asked for the keys of pull requests and issues only: %v", keys)
	}
}

func TestAnOpenedCommitHasItsTitleItsFullShaAndItsDiff(t *testing.T) {
	in := Input{Thread: Thread{ID: "msg_1", State: "open", Messages: []Message{
		{ID: "msg_1", Author: anna, Body: "https://github.com/acme/web-app/commit/4e1c9d2 and https://github.com/Acme/Web-App/commit/bbbbbbb and https://github.com/acme/web-app/commit/ccccccc", CreatedAt: at(1)},
	}}, Commits: []CommitInfo{
		{ArtifactID: "art_1", RepoKey: "acme/web-app", SHA: fullSHA, Name: "Retry with capped backoff"},
		{ArtifactID: "art_2", RepoKey: "acme/web-app", SHA: "bbbbbbb0000000000000000000000000000000bb", Name: "acme/web-app@bbbbbbb"}, // its first line was withheld
		{ArtifactID: "art_3", RepoKey: "acme/other", SHA: "ccccccc0000000000000000000000000000000cc", Name: "Another repo's commit"},
	}}
	o := Derive(in, 20)
	if len(o.References) != 3 {
		t.Fatalf("%+v", o.References)
	}
	if r := o.References[0]; r.Title != "Retry with capped backoff" || r.SHA != fullSHA || r.DiffArtifactID != "art_1" || r.Label != "acme/web-app@4e1c9d2" {
		t.Errorf("an opened commit: %+v", r)
	}
	if r := o.References[1]; r.Title != "" || r.SHA != "bbbbbbb0000000000000000000000000000000bb" || r.DiffArtifactID != "art_2" {
		t.Errorf("a withheld first line is no title: %+v", r)
	}
	if r := o.References[2]; r.Title != "" || r.SHA != "ccccccc" || r.DiffArtifactID != "" {
		t.Errorf("a commit of another repo is not this one: %+v", r)
	}
}
