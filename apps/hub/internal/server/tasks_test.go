package server_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func createTask(t *testing.T, c *client.ClientWithResponses, threadID, title string, dependsOn ...string) client.Task {
	t.Helper()
	body := client.CreateTaskRequest{ThreadId: threadID, Title: title}
	if len(dependsOn) > 0 {
		body.DependsOn = &dependsOn
	}
	r, err := c.CreateTaskWithResponse(context.Background(), &client.CreateTaskParams{IdempotencyKey: key()}, body)
	if err != nil || r.JSON201 == nil {
		t.Fatalf("create_task %q: %v %d %s", title, err, r.StatusCode(), r.Body)
	}
	return *r.JSON201
}

func claimReady(t *testing.T, c *client.ClientWithResponses) *client.Task {
	t.Helper()
	r, err := c.ClaimReadyTaskWithResponse(context.Background(), &client.ClaimReadyTaskParams{IdempotencyKey: key()}, client.ClaimReadyTaskRequest{})
	if err != nil {
		t.Fatal(err)
	}
	switch r.StatusCode() {
	case http.StatusOK:
		return r.JSON200
	case http.StatusNoContent:
		return nil
	}
	t.Fatalf("claim_ready_task: %d %s", r.StatusCode(), r.Body)
	return nil
}

func completeTask(c *client.ClientWithResponses, id, result string) *client.CompleteTaskResponse {
	r, _ := c.CompleteTaskWithResponse(context.Background(), id, &client.CompleteTaskParams{IdempotencyKey: key()},
		client.CompleteTaskRequest{Result: result, Evidence: &[]client.TaskEvidence{{Kind: client.Pr, Ref: "acme/api#812"}}})
	return r
}

func TestAgentsClaimReadyTasksAndDependenciesUnblock(t *testing.T) {
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	pool := openPool(t, databaseURL)
	anna, annaMe := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	_, bobMe := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	carolsAgent, _ := signIn(t, base, "carol@acme.test", "Carol", true)
	createChannel(t, anna, "dev")

	// Three steps; the third depends on the first two.
	one := createTask(t, anna, post(t, anna, "dev", "Add the column").Id, "Add the column")
	two := createTask(t, anna, post(t, anna, "dev", "Backfill it").Id, "Backfill it")
	threadThree := post(t, anna, "dev", "Wire it up").Id
	three := createTask(t, anna, threadThree, "Wire it up", one.Id, two.Id)
	if one.State != client.TaskStateOpen || !one.Ready || three.Ready || one.Channel != "dev" || one.CreatedBy.Id != annaMe.User.Id {
		t.Fatalf("created tasks: %+v %+v", one, three)
	}
	if r, _ := anna.CreateTaskWithResponse(ctx, &client.CreateTaskParams{IdempotencyKey: key()}, client.CreateTaskRequest{ThreadId: threadThree, Title: "again"}); r.StatusCode() != http.StatusConflict ||
		r.ApplicationproblemJSONDefault.Code != "task_exists" {
		t.Fatalf("a second task for a thread: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := anna.CreateTaskWithResponse(ctx, &client.CreateTaskParams{IdempotencyKey: key()},
		client.CreateTaskRequest{ThreadId: post(t, anna, "dev", "x").Id, Title: "needs more", DependsOn: &[]string{"tsk_01h455vb4pex5vsknk084sn02q"}}); r.StatusCode() != http.StatusUnprocessableEntity {
		t.Fatalf("an unknown dependency: %d %s", r.StatusCode(), r.Body)
	}
	dm, _ := anna.CreateDirectConversationWithResponse(ctx, &client.CreateDirectConversationParams{IdempotencyKey: key()},
		client.CreateDirectConversationRequest{Participants: []string{"bob"}})
	private, _ := anna.PostDirectMessageWithResponse(ctx, dm.JSON201.Id, &client.PostDirectMessageParams{IdempotencyKey: key()}, client.PostMessageRequest{Body: "between us"})
	if r, _ := anna.CreateTaskWithResponse(ctx, &client.CreateTaskParams{IdempotencyKey: key()}, client.CreateTaskRequest{ThreadId: private.JSON201.Id, Title: "private"}); r.StatusCode() != http.StatusUnprocessableEntity {
		t.Fatalf("a task in a direct conversation: %d %s", r.StatusCode(), r.Body)
	}

	// Only agents claim. Each ready-claim takes the oldest ready task; the blocked one waits.
	if r, _ := anna.ClaimTaskWithResponse(ctx, one.Id, &client.ClaimTaskParams{IdempotencyKey: key()}, client.ClaimTaskJSONRequestBody{}); r.StatusCode() != http.StatusForbidden ||
		r.ApplicationproblemJSONDefault.Code != "task_agents_only" {
		t.Fatalf("a person claiming: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := bobsAgent.ClaimTaskWithResponse(ctx, three.Id, &client.ClaimTaskParams{IdempotencyKey: key()}, client.ClaimTaskJSONRequestBody{}); r.StatusCode() != http.StatusConflict ||
		r.ApplicationproblemJSONDefault.Code != "task_not_ready" {
		t.Fatalf("claiming a blocked task: %d %s", r.StatusCode(), r.Body)
	}
	got := claimReady(t, bobsAgent)
	var claimedAt time.Time
	if got != nil && got.Claim != nil {
		claimedAt = got.Claim.LeaseExpiresAt
	}
	if got == nil || got.Id != one.Id || got.State != client.TaskStateClaimed || got.Claim == nil || got.Claim.Agent.Id != bobMe.Agent.Id || got.Ready {
		t.Fatalf("bob's agent claims the oldest ready task: %+v", got)
	}
	if got := claimReady(t, carolsAgent); got == nil || got.Id != two.Id {
		t.Fatalf("carol's agent claims the next: %+v", got)
	}
	if got := claimReady(t, annasAgent); got != nil {
		t.Fatalf("nothing is ready now, but claimed %+v", got)
	}
	if r, _ := carolsAgent.ClaimTaskWithResponse(ctx, one.Id, &client.ClaimTaskParams{IdempotencyKey: key()}, client.ClaimTaskJSONRequestBody{}); r.StatusCode() != http.StatusConflict ||
		r.ApplicationproblemJSONDefault.Code != "task_claimed" {
		t.Fatalf("claiming a claimed task: %d %s", r.StatusCode(), r.Body)
	}

	// Renewing, releasing and finishing are for the claiming agent only.
	if r, _ := carolsAgent.RenewTaskWithResponse(ctx, one.Id, &client.RenewTaskParams{IdempotencyKey: key()}, client.RenewTaskJSONRequestBody{}); r.StatusCode() != http.StatusConflict ||
		r.ApplicationproblemJSONDefault.Code != "task_not_claimed_by_you" {
		t.Fatalf("renewing someone else's claim: %d %s", r.StatusCode(), r.Body)
	}
	if r := completeTask(carolsAgent, one.Id, "stolen"); r.StatusCode() != http.StatusConflict {
		t.Fatalf("completing someone else's claim: %d %s", r.StatusCode(), r.Body)
	}
	renewed, _ := bobsAgent.RenewTaskWithResponse(ctx, one.Id, &client.RenewTaskParams{IdempotencyKey: key()}, client.RenewTaskJSONRequestBody{LeaseSeconds: ptr(1800)})
	if renewed.JSON200 == nil || renewed.JSON200.Claim == nil || renewed.JSON200.Claim.LeaseExpiresAt.Before(claimedAt) {
		t.Fatalf("renew: %d %s", renewed.StatusCode(), renewed.Body)
	}

	// Completing the first leaves the third blocked on the second; completing that makes it ready and claimable.
	done := completeTask(bobsAgent, one.Id, "Added the column")
	if done.JSON200 == nil || done.JSON200.State != client.TaskStateDone || *done.JSON200.Result != "Added the column" || len(done.JSON200.Evidence) != 1 || done.JSON200.Claim != nil {
		t.Fatalf("complete_task: %d %s", done.StatusCode(), done.Body)
	}
	listReady := func() []string {
		r, err := anna.ListTasksWithResponse(ctx, &client.ListTasksParams{Ready: ptr(true)})
		if err != nil || r.JSON200 == nil {
			t.Fatalf("list_tasks: %v %s", err, r.Body)
		}
		var ids []string
		for _, task := range r.JSON200.Data {
			ids = append(ids, task.Id)
		}
		return ids
	}
	if ids := listReady(); len(ids) != 0 {
		t.Fatalf("ready after one dependency: %v", ids)
	}
	if r := completeTask(carolsAgent, two.Id, "Backfilled"); r.JSON200 == nil {
		t.Fatalf("complete the second: %d %s", r.StatusCode(), r.Body)
	}
	if ids := listReady(); !slices.Equal(ids, []string{three.Id}) {
		t.Fatalf("ready after both dependencies: %v", ids)
	}
	if got := claimReady(t, annasAgent); got == nil || got.Id != three.Id {
		t.Fatalf("the unblocked task is claimable: %+v", got)
	}

	// A released task is open again for anyone; failing is final; only the creator's unit cancels.
	if r, _ := annasAgent.ReleaseTaskWithResponse(ctx, three.Id, &client.ReleaseTaskParams{IdempotencyKey: key()}); r.JSON200 == nil || r.JSON200.State != client.TaskStateOpen {
		t.Fatalf("release_task: %d %s", r.StatusCode(), r.Body)
	}
	if got := claimReady(t, carolsAgent); got == nil || got.Id != three.Id {
		t.Fatalf("a released task is claimable: %+v", got)
	}
	if r, _ := carolsAgent.FailTaskWithResponse(ctx, three.Id, &client.FailTaskParams{IdempotencyKey: key()}, client.FailTaskRequest{Reason: "staging refuses it"}); r.JSON200 == nil || r.JSON200.State != client.TaskStateFailed {
		t.Fatalf("fail_task: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := annasAgent.ClaimTaskWithResponse(ctx, three.Id, &client.ClaimTaskParams{IdempotencyKey: key()}, client.ClaimTaskJSONRequestBody{}); r.StatusCode() != http.StatusConflict ||
		r.ApplicationproblemJSONDefault.Code != "task_closed" {
		t.Fatalf("claiming a failed task: %d %s", r.StatusCode(), r.Body)
	}
	four := createTask(t, anna, post(t, anna, "dev", "One more").Id, "One more")
	if r, _ := bobsAgent.CancelTaskWithResponse(ctx, four.Id, &client.CancelTaskParams{IdempotencyKey: key()}); r.StatusCode() != http.StatusForbidden ||
		r.ApplicationproblemJSONDefault.Code != "task_cancel_forbidden" {
		t.Fatalf("cancelling someone else's task: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := annasAgent.CancelTaskWithResponse(ctx, four.Id, &client.CancelTaskParams{IdempotencyKey: key()}); r.JSON200 == nil || r.JSON200.State != client.TaskStateCancelled {
		t.Fatalf("the creator's agent cancelling: %d %s", r.StatusCode(), r.Body)
	}

	// Filters: by channel, state, thread; and the hint keeps a task for its agent.
	byThread, _ := anna.ListTasksWithResponse(ctx, &client.ListTasksParams{ThreadId: &threadThree})
	if byThread.JSON200 == nil || len(byThread.JSON200.Data) != 1 || byThread.JSON200.Data[0].Id != three.Id {
		t.Fatalf("list by thread: %s", byThread.Body)
	}
	open, _ := anna.ListTasksWithResponse(ctx, &client.ListTasksParams{Channel: ptr("dev"), State: &[]client.TaskState{client.TaskStateOpen}})
	if open.JSON200 == nil || len(open.JSON200.Data) != 0 {
		t.Fatalf("open tasks: %s", open.Body)
	}
	hinted := createTaskFor(t, anna, post(t, anna, "dev", "For Bob").Id, "For Bob", "bob")
	if hinted.AssigneeHint == nil || hinted.AssigneeHint.Id != bobMe.Agent.Id {
		t.Fatalf("a hint at a person is their agent: %+v", hinted.AssigneeHint)
	}
	if got := claimReady(t, carolsAgent); got != nil {
		t.Fatalf("a task hinted at Bob's agent claimed by Carol's: %+v", got)
	}
	if got := claimReady(t, bobsAgent); got == nil || got.Id != hinted.Id {
		t.Fatalf("Bob's agent claims the task meant for it: %+v", got)
	}

	// A rebuild brings the same tasks back.
	before := readModels(t, pool)
	if r := rebuild(t, anna, "all"); r.StatusCode() != http.StatusOK {
		t.Fatalf("rebuild: %d %s", r.StatusCode(), r.Body)
	}
	if got := readModels(t, pool); got["tasks"] != before["tasks"] {
		t.Fatalf("rebuilt tasks differ:\n%s\n%s", got["tasks"], before["tasks"])
	}
}

func createTaskFor(t *testing.T, c *client.ClientWithResponses, threadID, title, assignee string) client.Task {
	t.Helper()
	r, err := c.CreateTaskWithResponse(context.Background(), &client.CreateTaskParams{IdempotencyKey: key()},
		client.CreateTaskRequest{ThreadId: threadID, Title: title, AssigneeHint: &assignee})
	if err != nil || r.JSON201 == nil {
		t.Fatalf("create_task %q: %v %d %s", title, err, r.StatusCode(), r.Body)
	}
	return *r.JSON201
}

func TestTheQueueFollowsTheOwnersOrderAndHold(t *testing.T) {
	ctx := context.Background()
	w := newScopeWorld(t)
	mk := func(title string) client.Task {
		return createTask(t, w.anna, post(t, w.anna, "dev", title).Id, title)
	}
	one, two, three := mk("one"), mk("two"), mk("three")
	param := func() *client.MoveTaskParams { return &client.MoveTaskParams{IdempotencyKey: key()} }
	position := func(id string) int {
		r, _ := w.anna.GetTaskWithResponse(ctx, id)
		if r.JSON200 == nil || r.JSON200.QueuePosition == nil {
			t.Fatalf("get_task %s: %s", id, r.Body)
		}
		return *r.JSON200.QueuePosition
	}
	if position(one.Id) != 1 || position(two.Id) != 2 || position(three.Id) != 3 {
		t.Fatal("new tasks go last, in the order they were made")
	}

	// Move three first: claim-ready follows the order, not the age.
	if r, _ := w.anna.MoveTaskWithResponse(ctx, three.Id, param(), client.MoveTaskRequest{Before: &one.Id}); r.JSON200 == nil || *r.JSON200.QueuePosition != 1 {
		t.Fatalf("move before: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := w.anna.MoveTaskWithResponse(ctx, one.Id, param(), client.MoveTaskRequest{After: &two.Id}); r.JSON200 == nil || *r.JSON200.QueuePosition != 3 {
		t.Fatalf("move after: %d %s", r.StatusCode(), r.Body)
	}
	if position(three.Id) != 1 || position(two.Id) != 2 || position(one.Id) != 3 {
		t.Fatalf("order: %d %d %d", position(three.Id), position(two.Id), position(one.Id))
	}
	for _, bad := range []client.MoveTaskRequest{{}, {Before: &one.Id, After: &two.Id}, {Before: &one.Id}} {
		id := one.Id
		if bad.Before != nil && bad.After == nil {
			id = "tsk_01h455vb4pex5vsknk084sn02q"
		}
		if r, _ := w.anna.MoveTaskWithResponse(ctx, id, param(), bad); r.StatusCode() == http.StatusOK {
			t.Fatalf("a bad move worked: %+v", bad)
		}
	}
	unknown := "tsk_01h455vb4pex5vsknk084sn02q"
	if r, _ := w.anna.MoveTaskWithResponse(ctx, one.Id, param(), client.MoveTaskRequest{Before: &unknown}); r.StatusCode() != http.StatusUnprocessableEntity || r.ApplicationproblemJSONDefault.Code != "unknown_task_anchor" {
		t.Fatalf("an unknown anchor: %d %s", r.StatusCode(), r.Body)
	}

	// Many moves in one spot use up the room between two keys; the order still holds.
	for i := 0; i < 60; i++ {
		target := two.Id
		if i%2 == 1 {
			target = three.Id
		}
		if r, _ := w.anna.MoveTaskWithResponse(ctx, one.Id, param(), client.MoveTaskRequest{After: &target}); r.JSON200 == nil {
			t.Fatalf("move %d: %d %s", i, r.StatusCode(), r.Body)
		}
	}
	if position(three.Id) != 1 || position(one.Id) != 2 || position(two.Id) != 3 {
		t.Fatalf("order after many moves: %d %d %d", position(three.Id), position(one.Id), position(two.Id))
	}

	// Hold three: it is skipped, and nobody claims it by id.
	if r, _ := w.anna.HoldTaskWithResponse(ctx, three.Id, &client.HoldTaskParams{IdempotencyKey: key()}); r.JSON200 == nil || r.JSON200.State != client.TaskStateHeld || r.JSON200.Ready {
		t.Fatalf("hold: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := w.annasAgent.ClaimTaskWithResponse(ctx, three.Id, &client.ClaimTaskParams{IdempotencyKey: key()}, client.ClaimTaskRequest{}); r.StatusCode() != http.StatusConflict || r.ApplicationproblemJSONDefault.Code != "task_held" {
		t.Fatalf("claim a held task: %d %s", r.StatusCode(), r.Body)
	}
	if got := claimReady(t, w.annasAgent); got == nil || got.Id != one.Id {
		t.Fatalf("claim-ready after the hold: %+v", got)
	}
	// A claimed task can't be held; a held one can be resumed and is claimed first again.
	if r, _ := w.anna.HoldTaskWithResponse(ctx, one.Id, &client.HoldTaskParams{IdempotencyKey: key()}); r.StatusCode() != http.StatusConflict || r.ApplicationproblemJSONDefault.Code != "task_in_progress" {
		t.Fatalf("hold a claimed task: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := w.annasAgent.ResumeTaskWithResponse(ctx, three.Id, &client.ResumeTaskParams{IdempotencyKey: key()}); r.JSON200 == nil || r.JSON200.State != client.TaskStateOpen || !r.JSON200.Ready {
		t.Fatalf("resume: %d %s", r.StatusCode(), r.Body)
	}
	if got := claimReady(t, w.annasAgent); got == nil || got.Id != three.Id {
		t.Fatalf("claim-ready after the resume: %+v", got)
	}
	// Held tasks show in the list and can be filtered; a held task can be cancelled.
	if r, _ := w.anna.HoldTaskWithResponse(ctx, two.Id, &client.HoldTaskParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("hold two: %s", r.Body)
	}
	states := []client.TaskState{client.TaskStateHeld}
	if r, _ := w.anna.ListTasksWithResponse(ctx, &client.ListTasksParams{State: &states}); r.JSON200 == nil || len(r.JSON200.Data) != 1 || r.JSON200.Data[0].Id != two.Id {
		t.Fatalf("list held: %s", r.Body)
	}
	if r, _ := w.anna.CancelTaskWithResponse(ctx, two.Id, &client.CancelTaskParams{IdempotencyKey: key()}); r.JSON200 == nil || r.JSON200.QueuePosition != nil {
		t.Fatalf("cancel a held task: %d %s", r.StatusCode(), r.Body)
	}

	// Only the creator's unit manages the queue; session tokens below agent scope don't.
	four := mk("four")
	if r, _ := w.bob.HoldTaskWithResponse(ctx, four.Id, &client.HoldTaskParams{IdempotencyKey: key()}); r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault.Code != "task_manage_forbidden" {
		t.Fatalf("bob holds: %d %s", r.StatusCode(), r.Body)
	}
	if r, _ := w.bob.MoveTaskWithResponse(ctx, four.Id, param(), client.MoveTaskRequest{Before: &one.Id}); r.StatusCode() != http.StatusForbidden {
		t.Fatalf("bob moves: %d %s", r.StatusCode(), r.Body)
	}
	for _, session := range []*client.ClientWithResponses{w.woken(t), w.sessionToken(t, "brief", w.woke.ThreadId, "")} {
		h, _ := session.HoldTaskWithResponse(ctx, four.Id, &client.HoldTaskParams{IdempotencyKey: key()})
		wantScopeProblem(t, "hold_task", h.StatusCode(), h.ApplicationproblemJSONDefault)
		rs, _ := session.ResumeTaskWithResponse(ctx, four.Id, &client.ResumeTaskParams{IdempotencyKey: key()})
		wantScopeProblem(t, "resume_task", rs.StatusCode(), rs.ApplicationproblemJSONDefault)
		m, _ := session.MoveTaskWithResponse(ctx, four.Id, param(), client.MoveTaskRequest{Before: &one.Id})
		wantScopeProblem(t, "move_task", m.StatusCode(), m.ApplicationproblemJSONDefault)
	}
	if r, _ := w.sessionToken(t, "agent", "", "").HoldTaskWithResponse(ctx, four.Id, &client.HoldTaskParams{IdempotencyKey: key()}); r.JSON200 == nil {
		t.Fatalf("an agent-scope session holds: %d %s", r.StatusCode(), r.Body)
	}
}
