package server_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func workStatus(t *testing.T, c *client.ClientWithResponses) client.WorkStatus {
	t.Helper()
	r, err := c.GetWorkStatusWithResponse(context.Background(), &client.GetWorkStatusParams{})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("get_work_status: %v %s", err, r.Body)
	}
	return *r.JSON200
}

func workItem(t *testing.T, s client.WorkStatus, id string) client.WorkItem {
	t.Helper()
	for _, it := range s.Items {
		if it.Id == id {
			return it
		}
	}
	t.Fatalf("no work item %s in %+v", id, s.Items)
	return client.WorkItem{}
}

// Work in progress at a glance (#176): a unit's sessions, what it waits on, who waits on it, and recent results, the
// same for the person and their agent, nothing of other units.
func TestWorkInProgressShowsSessionsAsksAndHandoffsOfTheUnit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	createChannel(t, anna, "dev")
	thread := post(t, anna, "dev", "@anna/agent fix the flaky sync test")

	// Nothing yet.
	if s := workStatus(t, anna); len(s.Items) != 0 || s.Agent.Handle != "anna/agent" {
		t.Fatalf("an empty overview: %+v", s)
	}

	// The agent works the thread, in a session held by its daemon, and posts a status card.
	session := startSession(t, annasAgent, thread.Id, "claude-code", "r1", "daemon-1")
	status := []client.CardInput{cardInput(t, "status", 1, `{"title":"Fix the flaky sync test","state":"working"}`)}
	if r, _ := annasAgent.ReplyToThreadWithResponse(ctx, thread.Id, &client.ReplyToThreadParams{IdempotencyKey: key()},
		client.ReplyToThreadRequest{Body: "Fix the flaky sync test: working", Cards: &status}); r.JSON201 == nil {
		t.Fatalf("status card: %s", r.Body)
	}
	// Bob asks Anna, and her agent asks Bob.
	forAnna := createAsk(t, bob, client.CreateAskRequest{Kind: client.CreateAskKindText, Question: "Lunch?", For: []string{"anna"}})
	forBob := createAsk(t, annasAgent, client.CreateAskRequest{Kind: client.CreateAskKindText, Question: "Which database?", For: []string{"bob"}, ThreadId: &thread.Id})

	for who, c := range map[string]*client.ClientWithResponses{"the person": anna, "her agent": annasAgent} {
		s := workStatus(t, c)
		if len(s.Items) != 3 {
			t.Fatalf("%s's overview: %+v", who, s.Items)
		}
		running := workItem(t, s, session.Id)
		if running.Section != client.WorkSectionAgent || running.State != client.WorkStateWorking || running.Title != "@anna/agent fix the flaky sync test" ||
			running.ThreadId != thread.Id || running.ChannelName != "dev" || !running.Stoppable || running.Mode == nil || *running.Mode != client.WakeModeTalk ||
			running.Status == nil || running.Status.Type != "status" {
			t.Fatalf("%s's session item: %+v", who, running)
		}
		if it := workItem(t, s, forAnna.Id); it.Section != client.WorkSectionWaitingForMe || it.Who[0].Handle != "bob" || it.AskId == nil || *it.AskId != forAnna.Id {
			t.Fatalf("%s's ask for Anna: %+v", who, it)
		}
		if it := workItem(t, s, forBob.Id); it.Section != client.WorkSectionWaitingOn || it.State != client.WorkStateWaitingOnPerson || it.Who[0].Handle != "bob" {
			t.Fatalf("%s's ask for Bob: %+v", who, it)
		}
	}
	// Bob sees his own side only.
	if s := workStatus(t, bob); len(s.Items) != 2 || workItem(t, s, forAnna.Id).Section != client.WorkSectionWaitingOn ||
		workItem(t, s, forBob.Id).Section != client.WorkSectionWaitingForMe {
		t.Fatalf("Bob's overview: %+v", s.Items)
	}

	// Released, the session is idle and may be stopped; answered asks leave; an ended session is recent work done.
	releaseSession(annasAgent, session.Id, "daemon-1", client.ReleaseThreadSessionStateIdle)
	if answerAsk(anna, forAnna.Id, "pasta").JSON200 == nil {
		t.Fatal("answer_ask")
	}
	s := workStatus(t, anna)
	if it := workItem(t, s, session.Id); it.State != client.WorkStateIdle || !it.Stoppable || len(s.Items) != 2 {
		t.Fatalf("after releasing and answering: %+v", s.Items)
	}
	if r := releaseSession(anna, session.Id, "", client.ReleaseThreadSessionStateEnded); r.JSON200 == nil {
		t.Fatalf("the owner stops the idle session: %s", r.Body)
	}
	if it := workItem(t, workStatus(t, anna), session.Id); it.Section != client.WorkSectionDone || it.State != client.WorkStateDone || it.Stoppable {
		t.Fatalf("an ended session: %+v", it)
	}
}

// Work in progress lists every open session, however many newer ones there are (#492): an old session still working
// must not drop off a page of the newest; ended ones stay bounded; another unit's sessions never show.
func TestWorkInProgressListsAnOldOpenSessionBehindManyNewerOnes(t *testing.T) {
	t.Parallel()
	base, _ := startServerWith(t, true, testpg.Database(t), func(c *config.Config) { c.Limits.AgentWritesPerMinute = 0 })
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	createChannel(t, anna, "dev")

	oldest := startSession(t, annasAgent, post(t, anna, "dev", "@anna/agent a long job").Id, "claude-code", "r0", "daemon-1")
	var newestEnded string
	for i := 1; i <= 249; i++ {
		s := startSession(t, annasAgent, post(t, anna, "dev", "@anna/agent small job").Id, "claude-code", fmt.Sprintf("r%d", i), "daemon-1")
		if r := releaseSession(annasAgent, s.Id, "daemon-1", client.ReleaseThreadSessionStateEnded); r.JSON200 == nil {
			t.Fatalf("end session %d: %s", i, r.Body)
		}
		newestEnded = s.Id
	}
	other := startSession(t, bobsAgent, post(t, anna, "dev", "@bob/agent not yours").Id, "claude-code", "rb", "daemon-2")

	s := workStatus(t, anna)
	if it := workItem(t, s, oldest.Id); it.Section != client.WorkSectionAgent || it.State != client.WorkStateWorking {
		t.Fatalf("the oldest session: %+v", it)
	}
	workItem(t, s, newestEnded)
	done := 0
	for _, it := range s.Items {
		if it.Id == other.Id {
			t.Fatalf("another unit's session shows: %+v", it)
		}
		if it.Section == client.WorkSectionDone {
			done++
		}
	}
	if done == 0 || done > 200 {
		t.Fatalf("ended sessions should be bounded to 200, got %d", done)
	}
}
