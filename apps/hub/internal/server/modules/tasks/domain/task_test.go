package domain

import (
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

var t0 = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

// applyTask folds task events into a task's state; the dependencies are told by the test.
func applyTask(t Task, e kernel.Event) Task {
	switch ev := e.(type) {
	case TaskCreated:
		t = Task{Exists: true, ID: ev.TaskID, State: StateOpen, CreatedBy: "usr_anna", AssigneeHint: ev.AssigneeHint, DependenciesDone: len(ev.DependsOn) == 0}
	case TaskClaimed:
		t.State, t.ClaimedBy, t.LeaseExpiresAt = StateClaimed, ev.AgentID, ev.LeaseExpiresAt
	case TaskRenewed:
		t.LeaseExpiresAt = ev.LeaseExpiresAt
	case TaskReleased, TaskLeaseExpired:
		t.State, t.ClaimedBy = StateOpen, ""
	case TaskCompleted:
		t.State = StateDone
	case TaskFailed:
		t.State = StateFailed
	case TaskCancelled:
		t.State = StateCancelled
	case TaskHeld:
		t.State = StateHeld
	case TaskResumed:
		t.State = StateOpen
	}
	return t
}

var (
	created = TaskCreated{
		TaskID: "tsk_1", ThreadID: "msg_1", SpaceID: "spc_1", Channel: "dev", Title: "Add the column",
		Labels: map[string]string{}, DependsOn: []string{}, Refs: []string{},
	}
	bob   = Claimer{ID: "agt_bob", Agent: true}
	carol = Claimer{ID: "agt_carol", Agent: true}
	claim = TaskClaimed{TaskID: "tsk_1", AgentID: "agt_bob", LeaseExpiresAt: t0.Add(DefaultLease)}
)

func claimBy(by Claimer, lease time.Duration, now time.Time) func(Task) ([]kernel.Event, error) {
	return func(t Task) ([]kernel.Event, error) { return Claim(t, by, lease, now) }
}

func TestCreateNormalisesAndChecks(t *testing.T) {
	create := func(n NewTask) func(Task) ([]kernel.Event, error) {
		return func(Task) ([]kernel.Event, error) { return Create(n) }
	}
	base := NewTask{TaskID: "tsk_2", ThreadID: "msg_2", SpaceID: "spc_1", Channel: "dev", Title: "  Add the column "}
	kerneltest.Given(t, Task{}, applyTask).When(create(NewTask{
		TaskID: "tsk_2", ThreadID: "msg_2", SpaceID: "spc_1", Channel: "dev", Title: "  Add the column ",
		Labels: map[string]string{"area": " api "}, DependsOn: []string{"tsk_9", "tsk_1"}, Refs: []string{"ticket:ENG-1234"},
	})).Then(TaskCreated{
		TaskID: "tsk_2", ThreadID: "msg_2", SpaceID: "spc_1", Channel: "dev", Title: "Add the column",
		Labels: map[string]string{"area": "api"}, DependsOn: []string{"tsk_1", "tsk_9"}, Refs: []string{"ticket:ENG-1234"},
	})

	bad := func(mutate func(*NewTask), code string) {
		t.Helper()
		n := base
		mutate(&n)
		kerneltest.Given(t, Task{}, applyTask).When(create(n)).ThenError(code)
	}
	bad(func(n *NewTask) { n.Title = " " }, "invalid_task_title")
	bad(func(n *NewTask) { n.Title = "a\x1b[2J" }, "invalid_task_title")
	bad(func(n *NewTask) { n.Title = strings.Repeat("x", MaxTitleRunes+1) }, "invalid_task_title")
	bad(func(n *NewTask) { n.Labels = map[string]string{"Bad Key": "x"} }, "invalid_task_label")
	bad(func(n *NewTask) { n.DependsOn = []string{"tsk_1", "tsk_1"} }, "invalid_task_dependency")
	bad(func(n *NewTask) { n.DependsOn = []string{"tsk_2"} }, "invalid_task_dependency")
	bad(func(n *NewTask) { n.Refs = []string{"has space"} }, "invalid_task_ref")
}

func TestClaimTakesALeaseAndOnlyAgentsClaim(t *testing.T) {
	kerneltest.Given(t, Task{}, applyTask, created).When(claimBy(bob, 0, t0)).Then(claim)
	kerneltest.Given(t, Task{}, applyTask, created).When(claimBy(bob, 5*time.Minute, t0)).Then(
		TaskClaimed{TaskID: "tsk_1", AgentID: "agt_bob", LeaseExpiresAt: t0.Add(5 * time.Minute)})
	kerneltest.Given(t, Task{}, applyTask, created).When(claimBy(Claimer{ID: "usr_anna"}, 0, t0)).ThenError("task_agents_only")
	kerneltest.Given(t, Task{}, applyTask, created).When(claimBy(bob, time.Second, t0)).ThenError("invalid_lease")
	kerneltest.Given(t, Task{}, applyTask, created).When(claimBy(bob, 2*time.Hour, t0)).ThenError("invalid_lease")
	kerneltest.Given(t, Task{}, applyTask).When(claimBy(bob, 0, t0)).ThenError("task_not_found")
}

func TestALeaseHoldsUntilItEndsThenTheTaskIsOpenAgain(t *testing.T) {
	// While the lease holds, nobody else claims it.
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(claimBy(carol, 0, t0.Add(DefaultLease-time.Second))).ThenError("task_claimed")
	// Once it ended, the next claim records the expiry first, then the new claim.
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(claimBy(carol, 0, t0.Add(DefaultLease))).Then(
		TaskLeaseExpired{TaskID: "tsk_1", AgentID: "agt_bob"},
		TaskClaimed{TaskID: "tsk_1", AgentID: "agt_carol", LeaseExpiresAt: t0.Add(2 * DefaultLease)})
	// The sweep records the expiry on its own, and only for a lease that ended.
	expire := func(now time.Time) func(Task) ([]kernel.Event, error) {
		return func(task Task) ([]kernel.Event, error) { return Expire(task, now), nil }
	}
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(expire(t0.Add(DefaultLease))).Then(TaskLeaseExpired{TaskID: "tsk_1", AgentID: "agt_bob"})
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(expire(t0.Add(time.Minute))).ThenNothing()
	kerneltest.Given(t, Task{}, applyTask, created).When(expire(t0.Add(time.Hour))).ThenNothing()
}

func TestRenewReleaseAndFinishingNeedYourClaim(t *testing.T) {
	renew := func(id string, now time.Time) func(Task) ([]kernel.Event, error) {
		return func(task Task) ([]kernel.Event, error) { return Renew(task, id, 0, now) }
	}
	later := t0.Add(10 * time.Minute)
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(renew("agt_bob", later)).Then(
		TaskRenewed{TaskID: "tsk_1", LeaseExpiresAt: later.Add(DefaultLease)})
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(renew("agt_carol", later)).ThenError("task_not_claimed_by_you")
	kerneltest.Given(t, Task{}, applyTask, created).When(renew("agt_bob", later)).ThenError("task_not_claimed_by_you")
	// A lease that ended still counts until someone takes the task: late work isn't thrown away.
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(renew("agt_bob", t0.Add(time.Hour))).Then(
		TaskRenewed{TaskID: "tsk_1", LeaseExpiresAt: t0.Add(time.Hour + DefaultLease)})
	// Once the sweep or another agent opened it, it doesn't.
	expired := TaskLeaseExpired{TaskID: "tsk_1", AgentID: "agt_bob"}
	kerneltest.Given(t, Task{}, applyTask, created, claim, expired).When(renew("agt_bob", t0.Add(time.Hour))).ThenError("task_not_claimed_by_you")

	release := func(id string) func(Task) ([]kernel.Event, error) {
		return func(task Task) ([]kernel.Event, error) { return Release(task, id) }
	}
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(release("agt_bob")).Then(TaskReleased{TaskID: "tsk_1"})
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(release("agt_carol")).ThenError("task_not_claimed_by_you")
	// A released task can be claimed by someone else.
	kerneltest.Given(t, Task{}, applyTask, created, claim, TaskReleased{TaskID: "tsk_1"}).When(claimBy(carol, 0, t0)).Then(
		TaskClaimed{TaskID: "tsk_1", AgentID: "agt_carol", LeaseExpiresAt: t0.Add(DefaultLease)})
}

func TestCompleteAndFailRecordTheOutcome(t *testing.T) {
	complete := func(id, result string, ev ...Evidence) func(Task) ([]kernel.Event, error) {
		return func(task Task) ([]kernel.Event, error) { return Complete(task, id, result, ev) }
	}
	pr := Evidence{Kind: EvidencePR, Ref: "acme/api#812"}
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(complete("agt_bob", " Done. ", pr)).Then(
		TaskCompleted{TaskID: "tsk_1", Result: "Done.", Evidence: []Evidence{pr}})
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(complete("agt_carol", "Done.")).ThenError("task_not_claimed_by_you")
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(complete("agt_bob", "")).ThenError("invalid_task_result")
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(complete("agt_bob", "x", Evidence{Kind: "email", Ref: "a"})).ThenError("invalid_task_evidence")
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(complete("agt_bob", "x", Evidence{Kind: EvidenceLink, Ref: "has space"})).ThenError("invalid_task_evidence")
	done := TaskCompleted{TaskID: "tsk_1", Result: "Done."}
	kerneltest.Given(t, Task{}, applyTask, created, claim, done).When(complete("agt_bob", "again")).ThenError("task_closed")

	fail := func(id, reason string) func(Task) ([]kernel.Event, error) {
		return func(task Task) ([]kernel.Event, error) { return Fail(task, id, reason) }
	}
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(fail("agt_bob", "Staging refuses the migration")).Then(
		TaskFailed{TaskID: "tsk_1", Reason: "Staging refuses the migration"})
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(fail("agt_carol", "no")).ThenError("task_not_claimed_by_you")
	kerneltest.Given(t, Task{}, applyTask, created, claim, TaskFailed{TaskID: "tsk_1", Reason: "x"}).When(claimBy(carol, 0, t0)).ThenError("task_closed")
}

func TestATaskIsReadyWhenItsDependenciesAreDone(t *testing.T) {
	// The test tells the fold whether the dependencies are done: it is state the app reads from the other tasks.
	blocked := TaskCreated{TaskID: "tsk_4", Title: "Wire it up", DependsOn: []string{"tsk_1", "tsk_2"}, Labels: map[string]string{}, Refs: []string{}}
	claim4 := func(task Task) ([]kernel.Event, error) { return Claim(task, bob, 0, t0) }
	kerneltest.Given(t, Task{}, applyTask, blocked).When(claim4).ThenError("task_not_ready")

	task := applyTask(Task{}, blocked)
	if Claimable(task, "agt_bob", t0) {
		t.Fatal("a task with unfinished dependencies is not claimable")
	}
	task.DependenciesDone = true
	if !Claimable(task, "agt_bob", t0) {
		t.Fatal("a task whose dependencies are done is claimable")
	}
	kerneltest.Given(t, task, applyTask).When(claim4).Then(
		TaskClaimed{TaskID: "tsk_4", AgentID: "agt_bob", LeaseExpiresAt: t0.Add(DefaultLease)})
}

func TestClaimableSkipsHintedClaimedAndClosedTasks(t *testing.T) {
	open := Task{Exists: true, ID: "tsk_1", State: StateOpen, DependenciesDone: true}
	hinted := open
	hinted.AssigneeHint = "agt_carol"
	claimed := Task{Exists: true, ID: "tsk_1", State: StateClaimed, ClaimedBy: "agt_carol", LeaseExpiresAt: t0.Add(time.Minute), DependenciesDone: true}
	for name, c := range map[string]struct {
		task Task
		now  time.Time
		want bool
	}{
		"open":                      {open, t0, true},
		"hinted at the claimer":     {withHint(open, "agt_bob"), t0, true},
		"hinted at someone else":    {hinted, t0, false},
		"claimed, lease holds":      {claimed, t0, false},
		"claimed, lease ended":      {claimed, t0.Add(time.Minute), true},
		"done":                      {Task{Exists: true, State: StateDone, DependenciesDone: true}, t0, false},
		"cancelled":                 {Task{Exists: true, State: StateCancelled, DependenciesDone: true}, t0, false},
		"a task that doesn't exist": {Task{}, t0, false},
	} {
		if got := Claimable(c.task, "agt_bob", c.now); got != c.want {
			t.Errorf("%s: claimable = %v, want %v", name, got, c.want)
		}
	}
}

func withHint(t Task, hint string) Task { t.AssigneeHint = hint; return t }

func TestCancelIsForTheCreatorsUnit(t *testing.T) {
	cancel := func(actor string) func(Task) ([]kernel.Event, error) {
		return func(task Task) ([]kernel.Event, error) {
			return Cancel(task, Canceller{ActorID: actor, Unit: []string{"usr_anna", "agt_anna"}})
		}
	}
	cancelled := TaskCancelled{TaskID: "tsk_1"}
	kerneltest.Given(t, Task{}, applyTask, created).When(cancel("usr_anna")).Then(cancelled)
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(cancel("agt_anna")).Then(cancelled)
	kerneltest.Given(t, Task{}, applyTask, created).When(cancel("usr_bob")).ThenError("task_cancel_forbidden")
	kerneltest.Given(t, Task{}, applyTask, created, cancelled).When(cancel("usr_anna")).ThenNothing()
	kerneltest.Given(t, Task{}, applyTask, created, claim, TaskCompleted{TaskID: "tsk_1", Result: "ok"}).When(cancel("usr_anna")).ThenError("task_closed")
	kerneltest.Given(t, Task{}, applyTask).When(cancel("usr_anna")).ThenError("task_not_found")
}

var annasUnit = []string{"usr_anna", "agt_anna"}

func manager(actor string) Manager { return Manager{ActorID: actor, Unit: annasUnit} }

func TestHoldAndResumeAreForTheCreatorsUnit(t *testing.T) {
	hold := func(actor string) func(Task) ([]kernel.Event, error) {
		return func(task Task) ([]kernel.Event, error) { return Hold(task, manager(actor)) }
	}
	resume := func(actor string) func(Task) ([]kernel.Event, error) {
		return func(task Task) ([]kernel.Event, error) { return Resume(task, manager(actor)) }
	}
	held, resumed := TaskHeld{TaskID: "tsk_1"}, TaskResumed{TaskID: "tsk_1"}
	kerneltest.Given(t, Task{}, applyTask, created).When(hold("usr_anna")).Then(held)
	kerneltest.Given(t, Task{}, applyTask, created).When(hold("agt_anna")).Then(held)
	kerneltest.Given(t, Task{}, applyTask, created).When(hold("usr_bob")).ThenError("task_manage_forbidden")
	kerneltest.Given(t, Task{}, applyTask, created, held).When(hold("usr_anna")).ThenNothing()
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(hold("usr_anna")).ThenError("task_in_progress")
	kerneltest.Given(t, Task{}, applyTask, created, TaskCancelled{TaskID: "tsk_1"}).When(hold("usr_anna")).ThenError("task_closed")
	kerneltest.Given(t, Task{}, applyTask).When(hold("usr_anna")).ThenError("task_not_found")

	kerneltest.Given(t, Task{}, applyTask, created, held).When(resume("usr_anna")).Then(resumed)
	kerneltest.Given(t, Task{}, applyTask, created, held).When(resume("usr_bob")).ThenError("task_manage_forbidden")
	kerneltest.Given(t, Task{}, applyTask, created).When(resume("usr_anna")).ThenNothing()
	kerneltest.Given(t, Task{}, applyTask, created, held, TaskCancelled{TaskID: "tsk_1"}).When(resume("usr_anna")).ThenError("task_closed")
}

func TestHeldTasksAreNeverClaimed(t *testing.T) {
	held := TaskHeld{TaskID: "tsk_1"}
	kerneltest.Given(t, Task{}, applyTask, created, held).When(claimBy(bob, 0, t0)).ThenError("task_held")
	kerneltest.Given(t, Task{}, applyTask, created, held, TaskResumed{TaskID: "tsk_1"}).When(claimBy(bob, 0, t0)).Then(claim)
	if Claimable(Task{Exists: true, State: StateHeld, DependenciesDone: true}, "agt_bob", t0) {
		t.Error("a held task is claimable")
	}
	// A held task can still be cancelled.
	kerneltest.Given(t, Task{}, applyTask, created, held).When(func(task Task) ([]kernel.Event, error) {
		return Cancel(task, Canceller{ActorID: "usr_anna", Unit: annasUnit})
	}).Then(TaskCancelled{TaskID: "tsk_1"})
}

func TestMoveNamesOneOtherTask(t *testing.T) {
	move := func(actor, before, after string) func(Task) ([]kernel.Event, error) {
		return func(task Task) ([]kernel.Event, error) { return Move(task, manager(actor), before, after) }
	}
	kerneltest.Given(t, Task{}, applyTask, created).When(move("usr_anna", "tsk_2", "")).Then(TaskMoved{TaskID: "tsk_1", BeforeID: "tsk_2"})
	kerneltest.Given(t, Task{}, applyTask, created).When(move("agt_anna", "", "tsk_2")).Then(TaskMoved{TaskID: "tsk_1", AfterID: "tsk_2"})
	kerneltest.Given(t, Task{}, applyTask, created, TaskHeld{TaskID: "tsk_1"}).When(move("usr_anna", "tsk_2", "")).Then(TaskMoved{TaskID: "tsk_1", BeforeID: "tsk_2"})
	kerneltest.Given(t, Task{}, applyTask, created, claim).When(move("usr_anna", "tsk_2", "")).Then(TaskMoved{TaskID: "tsk_1", BeforeID: "tsk_2"})
	kerneltest.Given(t, Task{}, applyTask, created).When(move("usr_anna", "", "")).ThenError("invalid_task_move")
	kerneltest.Given(t, Task{}, applyTask, created).When(move("usr_anna", "tsk_2", "tsk_3")).ThenError("invalid_task_move")
	kerneltest.Given(t, Task{}, applyTask, created).When(move("usr_anna", "tsk_1", "")).ThenError("invalid_task_move")
	kerneltest.Given(t, Task{}, applyTask, created).When(move("usr_bob", "tsk_2", "")).ThenError("task_manage_forbidden")
	kerneltest.Given(t, Task{}, applyTask, created, TaskCancelled{TaskID: "tsk_1"}).When(move("usr_anna", "tsk_2", "")).ThenError("task_closed")
	kerneltest.Given(t, Task{}, applyTask).When(move("usr_anna", "tsk_2", "")).ThenError("task_not_found")
}
