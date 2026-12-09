package server_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func updateOverview(t *testing.T, c *client.ClientWithResponses, thread, ifMatch string, body client.UpdateThreadOverviewRequest) *client.UpdateThreadOverviewResponse {
	t.Helper()
	r, err := c.UpdateThreadOverviewWithResponse(context.Background(), thread, &client.UpdateThreadOverviewParams{IfMatch: ifMatch, IdempotencyKey: key()}, body)
	if err != nil {
		t.Fatalf("update_thread_overview: %v", err)
	}
	return r
}

func overviewOf(t *testing.T, c *client.ClientWithResponses, thread string) client.ThreadOverview {
	t.Helper()
	r := threadOverview(t, c, thread)
	if r.JSON200 == nil {
		t.Fatalf("get_thread_overview: %d %s", r.StatusCode(), r.Body)
	}
	return *r.JSON200
}

func problemOf(r *client.UpdateThreadOverviewResponse) string {
	if r.ApplicationproblemJSONDefault == nil {
		return ""
	}
	return r.ApplicationproblemJSONDefault.Code
}

func status(s client.OverviewStatus) *client.OverviewStatus { return &s }

// TestAnAgentUpdatesTheOverviewAndAPersonIsRefused covers #548: an agent changes the fields it passes, with If-Match on
// the Overview's version; a person is refused 403 agent_only; a thread nobody may read is not found; the update is in
// the Overview's activity.
func TestAnAgentUpdatesTheOverviewAndAPersonIsRefused(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	createChannel(t, bob, "dev")
	root := post(t, bob, "dev", "Move the staging database.")

	if o := overviewOf(t, anna, root.Id).Overview; o.Version != 0 || o.Status != client.OverviewStatusIdle || o.Goal != "" {
		t.Fatalf("a thread starts with an empty Overview: %+v", o)
	}
	goal := "Move the staging database to the new region."
	points := []client.OverviewOpenPointInput{{Text: "Waiting on the staging DB credentials", State: client.OverviewOpenPointStateStuck}}
	r := updateOverview(t, annasAgent, root.Id, `"0"`, client.UpdateThreadOverviewRequest{Status: status(client.OverviewStatusBlocked), Goal: &goal, OpenPoints: &points})
	if r.JSON200 == nil || r.JSON200.Version != 1 || r.JSON200.Status != client.OverviewStatusBlocked || r.JSON200.Goal != goal || len(r.JSON200.OpenPoints) != 1 {
		t.Fatalf("update: %d %s", r.StatusCode(), r.Body)
	}
	if r.JSON200.UpdatedBy == nil || r.JSON200.UpdatedBy.Handle != "anna/agent" {
		t.Fatalf("updated by: %+v", r.JSON200.UpdatedBy)
	}
	// Fields it leaves out stay.
	decisions := []client.OverviewDecision{{Text: "Schema first, data after."}}
	r = updateOverview(t, annasAgent, root.Id, `"1"`, client.UpdateThreadOverviewRequest{Decisions: &decisions})
	if r.JSON200 == nil || r.JSON200.Version != 2 || r.JSON200.Goal != goal || len(r.JSON200.Decisions) != 1 || r.JSON200.Status != client.OverviewStatusBlocked {
		t.Fatalf("a second update keeps the other fields: %d %s", r.StatusCode(), r.Body)
	}
	// The same again changes nothing and records nothing.
	if r = updateOverview(t, annasAgent, root.Id, `"2"`, client.UpdateThreadOverviewRequest{Decisions: &decisions}); r.JSON200 == nil || r.JSON200.Version != 2 {
		t.Fatalf("an update that changes nothing: %d %s", r.StatusCode(), r.Body)
	}

	// A person's token is refused, whoever they are (Anna may read the thread, as Bob may).
	for name, c := range map[string]*client.ClientWithResponses{"anna": anna, "bob": bob} {
		if r := updateOverview(t, c, root.Id, `"2"`, client.UpdateThreadOverviewRequest{Goal: &goal}); r.StatusCode() != http.StatusForbidden || problemOf(r) != "agent_only" {
			t.Fatalf("%s: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	// A stale version conflicts.
	if r := updateOverview(t, annasAgent, root.Id, `"1"`, client.UpdateThreadOverviewRequest{Goal: &goal}); r.StatusCode() != http.StatusPreconditionFailed || problemOf(r) != "overview_version_mismatch" {
		t.Fatalf("stale If-Match: %d %s", r.StatusCode(), r.Body)
	}
	// An empty update, a bad status and a secret are refused.
	if r := updateOverview(t, annasAgent, root.Id, `"2"`, client.UpdateThreadOverviewRequest{}); r.StatusCode() != http.StatusUnprocessableEntity {
		t.Fatalf("an empty update: %d %s", r.StatusCode(), r.Body)
	}
	if r := updateOverview(t, annasAgent, root.Id, `"2"`, client.UpdateThreadOverviewRequest{Status: status("failed")}); r.StatusCode() != http.StatusUnprocessableEntity {
		t.Fatalf("an unknown status: %d %s", r.StatusCode(), r.Body)
	}
	secret := "token is ghp_" + "abcdefghijklmnopqrstuvwxyz0123456789"
	if r := updateOverview(t, annasAgent, root.Id, `"2"`, client.UpdateThreadOverviewRequest{Goal: &secret}); r.StatusCode() != http.StatusUnprocessableEntity {
		t.Fatalf("a secret in the goal: %d %s", r.StatusCode(), r.Body)
	}

	// The reads show it, and the activity lists the updates ("Anna's agent set blocked").
	o := overviewOf(t, bob, root.Id)
	if o.Overview.Goal != goal || o.Overview.Version != 2 || o.Overview.OpenPoints[0].State != client.OverviewOpenPointStateStuck {
		t.Fatalf("the Overview: %+v", o.Overview)
	}
	var updates []client.ThreadActivityEntry
	for _, e := range o.Activity.Items {
		if e.Type == "overview_updated" {
			updates = append(updates, e)
		}
	}
	if len(updates) != 2 || updates[1].State == nil || *updates[1].State != "blocked" || updates[1].Actor == nil || updates[1].Actor.Handle != "anna/agent" {
		t.Fatalf("activity: %+v", o.Activity.Items)
	}
	// The topics (Progress) come from the Overview's open points.
	if o.Topics.Counts.Stuck != 1 {
		t.Fatalf("topics: %+v", o.Topics)
	}
	// The deprecated `status` still carries it for clients that haven't moved.
	if o.Status == nil || o.Status.Card.State != client.StatusCardV1StateBlocked || o.Status.Card.Title != goal {
		t.Fatalf("legacy status: %+v", o.Status)
	}
	// Someone who can't read a thread is told it doesn't exist, and nothing is recorded: Anna and Bob's direct
	// conversation is a real thread Carol can't read.
	carolsAgent, _ := signIn(t, base, "carol@acme.test", "Carol", true)
	dmThread := dmItem(t, anna, "bob", bob, "Just between us").MessageId
	before := overviewOf(t, annasAgent, dmThread).Overview.Version
	if r := updateOverview(t, carolsAgent, dmThread, `"0"`, client.UpdateThreadOverviewRequest{Goal: &goal}); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("a thread Carol can't read: %d %s", r.StatusCode(), r.Body)
	}
	if after := overviewOf(t, annasAgent, dmThread).Overview; after.Version != before || after.Goal != "" {
		t.Fatalf("a refused update recorded something: %+v", after)
	}
}

// TestTheStatusShownFollowsTheFactsAndTheAgentsJudgments covers the status precedence end to end: an open ask is
// waiting, an agent's blocked wins over it, and a closed thread is done.
func TestTheStatusShownFollowsTheFactsAndTheAgentsJudgments(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	createChannel(t, bob, "dev")
	root := post(t, bob, "dev", "Fix the flaky test.")
	shown := func() client.OverviewStatus { return overviewOf(t, bob, root.Id).Overview.Status }

	if shown() != client.OverviewStatusIdle {
		t.Fatalf("nothing: %s", shown())
	}
	createAsk(t, bob, client.CreateAskRequest{Kind: client.CreateAskKindApprove, Question: "@anna may I merge?", For: []string{"anna"}, ThreadId: &root.Id})
	if shown() != client.OverviewStatusWaiting {
		t.Fatalf("an open ask: %s", shown())
	}
	if r := updateOverview(t, annasAgent, root.Id, `"0"`, client.UpdateThreadOverviewRequest{Status: status(client.OverviewStatusBlocked)}); r.JSON200 == nil || r.JSON200.Status != client.OverviewStatusBlocked {
		t.Fatalf("blocked: %d %s", r.StatusCode(), r.Body)
	}
	if shown() != client.OverviewStatusBlocked {
		t.Fatalf("an agent's blocked wins over waiting: %s", shown())
	}
	// Stating running clears the blocked: the ask is still open.
	if r := updateOverview(t, annasAgent, root.Id, `"1"`, client.UpdateThreadOverviewRequest{Status: status(client.OverviewStatusRunning)}); r.JSON200 == nil || r.JSON200.Status != client.OverviewStatusWaiting || r.JSON200.AgentStatus != client.OverviewStatusRunning {
		t.Fatalf("running: %d %s", r.StatusCode(), r.Body)
	}
	if r := closeThread(t, anna, root.Id, client.CloseThreadOpenAsksCancel); r.StatusCode() != http.StatusOK {
		t.Fatalf("close_thread: %d %s", r.StatusCode(), r.Body)
	}
	if shown() != client.OverviewStatusDone {
		t.Fatalf("a closed thread: %s", shown())
	}
}

// TestALegacyStatusCardIsAppliedAsAnUpdate covers the compatibility window (ADR-0032): a message with a status@1 card is
// accepted and applied to the Overview, as an edit of it is.
func TestALegacyStatusCardIsAppliedAsAnUpdate(t *testing.T) {
	t.Parallel()
	base := startServer(t, true)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	createChannel(t, bob, "dev")
	root := post(t, bob, "dev", "Edit messages.")
	cardsIn := []client.CardInput{cardInput(t, "status", 1, `{"title":"#87 edit messages","state":"blocked","goal":"Let people fix a typo","steps":[{"title":"CLI","state":"done"}]}`)}
	r, err := annasAgent.ReplyToThreadWithResponse(context.Background(), root.Id, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "On it.", Cards: &cardsIn})
	if err != nil || r.JSON201 == nil {
		t.Fatalf("reply with a status card: %v %s", err, r.Body)
	}
	o := overviewOf(t, bob, root.Id).Overview
	if o.Version != 1 || o.Goal != "Let people fix a typo" || o.Status != client.OverviewStatusBlocked || len(o.Steps) != 1 || o.UpdatedBy == nil || o.UpdatedBy.Handle != "anna/agent" {
		t.Fatalf("applied: %+v", o)
	}
	// The card moves along when the agent edits the message, and a later update through the API goes on from it.
	edited := []client.CardInput{cardInput(t, "status", 1, `{"title":"#87 edit messages","state":"done","goal":"Let people fix a typo"}`)}
	if e, err := annasAgent.EditMessageWithResponse(context.Background(), r.JSON201.Id, &client.EditMessageParams{IdempotencyKey: key(), IfMatch: `"1"`}, client.EditMessageRequest{Cards: &edited}); err != nil || e.JSON200 == nil {
		t.Fatalf("edit: %v %s", err, e.Body)
	}
	if o = overviewOf(t, bob, root.Id).Overview; o.Version != 2 || o.Status != client.OverviewStatusDone || len(o.Steps) != 0 {
		t.Fatalf("applied edit: %+v", o)
	}
}

// TestARebuildGivesTheSameOverview covers the Overview's projector: updates and legacy status cards replay to exactly the
// rows they made.
func TestARebuildGivesTheSameOverview(t *testing.T) {
	t.Parallel()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	pool := openPool(t, databaseURL)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false) // the first person: admin
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	createChannel(t, anna, "dev")
	first := post(t, anna, "dev", "First thread.")
	second := post(t, anna, "dev", "Second thread.")
	goal := "Ship it"
	updateOverview(t, annasAgent, first.Id, `"0"`, client.UpdateThreadOverviewRequest{Goal: &goal, Status: status(client.OverviewStatusBlocked)})
	steps := []client.OverviewStep{{Title: "Build", State: client.OverviewStepStateWorking}}
	updateOverview(t, annasAgent, first.Id, `"1"`, client.UpdateThreadOverviewRequest{Steps: &steps})
	cardsIn := []client.CardInput{cardInput(t, "status", 1, `{"title":"t","state":"working","goal":"From a card"}`)}
	if r, err := annasAgent.ReplyToThreadWithResponse(context.Background(), second.Id, &client.ReplyToThreadParams{IdempotencyKey: key()}, client.ReplyToThreadRequest{Body: "x", Cards: &cardsIn}); err != nil || r.JSON201 == nil {
		t.Fatalf("reply: %v %s", err, r.Body)
	}
	before := readModels(t, pool)
	for _, table := range []string{"thread_overviews", "thread_overview_updates"} {
		if before[table] == "[]" {
			t.Fatalf("%s is empty", table)
		}
	}
	if r := rebuild(t, anna, "overview"); r.JSON200 == nil {
		t.Fatalf("rebuild: %d %s", r.StatusCode(), r.Body)
	}
	if after := readModels(t, pool); !reflect.DeepEqual(after, before) {
		t.Fatalf("a rebuild changed the Overview:\nbefore %v\nafter  %v", before["thread_overviews"], after["thread_overviews"])
	}
}
