// Package domain holds the task rules (ADR-0010, domain model §2): granular work that is a thread with state. An
// agent claims a task with a lease, renews it while it works, and completes or fails it; a task is ready when all
// its dependencies are done. Pure: no IO; time comes in as an argument.
package domain

import (
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Event types.
const (
	TypeTaskCreated      = "task.created"
	TypeTaskClaimed      = "task.claimed"
	TypeTaskRenewed      = "task.renewed"
	TypeTaskReleased     = "task.released"
	TypeTaskLeaseExpired = "task.lease_expired"
	TypeTaskCompleted    = "task.completed"
	TypeTaskFailed       = "task.failed"
	TypeTaskCancelled    = "task.cancelled"
	TypeTaskHeld         = "task.held"
	TypeTaskResumed      = "task.resumed"
	TypeTaskMoved        = "task.moved"
)

// States of a task.
const (
	StateOpen      = "open"
	StateClaimed   = "claimed"
	StateHeld      = "held" // open work the owner put on hold: never claimed until resumed
	StateDone      = "done"
	StateFailed    = "failed"
	StateCancelled = "cancelled"
)

// Limits and defaults.
const (
	DefaultLease    = 15 * time.Minute
	MinLease        = 30 * time.Second
	MaxLease        = time.Hour
	MaxTitleRunes   = 200
	MaxResultRunes  = 4000
	MaxLabels       = 10
	MaxDependencies = 20
	MaxRefs         = 10
	MaxEvidence     = 10
	maxRefRunes     = 200
	maxEvidenceRef  = 300
)

// Evidence kinds.
const (
	EvidencePR     = "pr"
	EvidenceCommit = "commit"
	EvidenceLink   = "link"
)

// Evidence is a pointer to what a completed task produced.
type Evidence struct {
	Kind string `json:"kind"`
	Ref  string `json:"ref"`
}

// TaskCreated records a new task: a thread with state.
type TaskCreated struct {
	TaskID       string            `json:"task_id"`
	ThreadID     string            `json:"thread_id"`
	SpaceID      string            `json:"space_id"`
	Channel      string            `json:"channel"`
	Title        string            `json:"title"`
	Labels       map[string]string `json:"labels"`
	DependsOn    []string          `json:"depends_on"`
	AssigneeHint string            `json:"assignee_hint,omitempty"`
	Refs         []string          `json:"refs"`
}

// EventType implements kernel.Event.
func (TaskCreated) EventType() string { return TypeTaskCreated }

// TaskClaimed records that an agent claimed a task with a lease.
type TaskClaimed struct {
	TaskID         string    `json:"task_id"`
	AgentID        string    `json:"agent_id"`
	LeaseExpiresAt time.Time `json:"lease_expires_at"`
}

// EventType implements kernel.Event.
func (TaskClaimed) EventType() string { return TypeTaskClaimed }

// TaskRenewed records a longer lease.
type TaskRenewed struct {
	TaskID         string    `json:"task_id"`
	LeaseExpiresAt time.Time `json:"lease_expires_at"`
}

// EventType implements kernel.Event.
func (TaskRenewed) EventType() string { return TypeTaskRenewed }

// TaskReleased records that the claiming agent gave the task back.
type TaskReleased struct {
	TaskID string `json:"task_id"`
}

// EventType implements kernel.Event.
func (TaskReleased) EventType() string { return TypeTaskReleased }

// TaskLeaseExpired records that a lease ended without a renewal: the task is open again.
type TaskLeaseExpired struct {
	TaskID  string `json:"task_id"`
	AgentID string `json:"agent_id"`
}

// EventType implements kernel.Event.
func (TaskLeaseExpired) EventType() string { return TypeTaskLeaseExpired }

// TaskCompleted records that the claiming agent finished the task.
type TaskCompleted struct {
	TaskID   string     `json:"task_id"`
	Result   string     `json:"result"`
	Evidence []Evidence `json:"evidence"`
}

// EventType implements kernel.Event.
func (TaskCompleted) EventType() string { return TypeTaskCompleted }

// TaskFailed records that the claiming agent could not finish the task.
type TaskFailed struct {
	TaskID string `json:"task_id"`
	Reason string `json:"reason"`
}

// EventType implements kernel.Event.
func (TaskFailed) EventType() string { return TypeTaskFailed }

// TaskCancelled records that the task isn't needed any more.
type TaskCancelled struct {
	TaskID string `json:"task_id"`
}

// EventType implements kernel.Event.
func (TaskCancelled) EventType() string { return TypeTaskCancelled }

// TaskHeld records that the task was put on hold: nobody claims it until it is resumed.
type TaskHeld struct {
	TaskID string `json:"task_id"`
}

// EventType implements kernel.Event.
func (TaskHeld) EventType() string { return TypeTaskHeld }

// TaskResumed records that a held task is open again.
type TaskResumed struct {
	TaskID string `json:"task_id"`
}

// EventType implements kernel.Event.
func (TaskResumed) EventType() string { return TypeTaskResumed }

// TaskMoved records that the task moved in the queue: right before BeforeID or right after AfterID (exactly one is
// set). Where that lands is worked out when the event is projected, so the log stays the same however the order is stored.
type TaskMoved struct {
	TaskID   string `json:"task_id"`
	BeforeID string `json:"before_id,omitempty"`
	AfterID  string `json:"after_id,omitempty"`
}

// EventType implements kernel.Event.
func (TaskMoved) EventType() string { return TypeTaskMoved }

// Task is what deciding about a task needs to know.
type Task struct {
	Exists           bool
	ID               string
	State            string
	CreatedBy        string
	ClaimedBy        string    // the agent, while claimed
	LeaseExpiresAt   time.Time // while claimed
	AssigneeHint     string
	DependenciesDone bool // every task it depends on is done
}

// Errors.
var (
	ErrTaskNotFound = kernel.NotFound("task_not_found", "no task with this id",
		"List tasks with hub tasks (GET /v1/tasks).")
	ErrInvalidTitle = kernel.Invalid("invalid_task_title", "a task needs a title of 1 to 200 characters without control characters",
		"Describe the step in one short line.")
	ErrInvalidLabel = kernel.Invalid("invalid_task_label", "a label is not valid, or there are too many",
		"Use at most 10 labels as key=value: lowercase letters, digits, '.', '_' or '-' in the key; the value up to 64 characters.")
	ErrInvalidRef = kernel.Invalid("invalid_task_ref", "a ref is not valid, or there are too many",
		"Use at most 10 refs of up to 200 characters without spaces, such as ticket:ENG-1234 or pr:acme/web-app#812.")
	ErrInvalidDependency = kernel.Invalid("invalid_task_dependency", "a dependency is not valid, or there are too many",
		"Name at most 20 other tasks by id (tsk_…), each once.")
	ErrInvalidLease = kernel.Invalid("invalid_lease", "the lease must be between 30 seconds and one hour",
		"Pass lease_seconds from 30 to 3600, or leave it out for 15 minutes.")
	ErrInvalidResult = kernel.Invalid("invalid_task_result", "the text is empty, too long or has control characters",
		"Write 1 to 4000 characters of plain text; newlines are fine.")
	ErrInvalidEvidence = kernel.Invalid("invalid_task_evidence", "the evidence is not valid, or there is too much",
		"Give at most 10 items, each a kind (pr, commit or link) and a ref of up to 300 characters without spaces.")
	ErrAgentsOnly = kernel.Forbidden("task_agents_only", "only an agent claims and works tasks",
		"Use your agent's token: a task is claimed by the agent that works it.")
	ErrTaskClosed = kernel.Conflict("task_closed", "this task is done, failed or cancelled",
		"Closed tasks stay closed. Create a new task to try again.")
	ErrTaskClaimed = kernel.Conflict("task_claimed", "another agent holds this task's lease",
		"Claim another task (hub tasks claim --ready), or wait until the lease ends.")
	ErrTaskNotReady = kernel.Conflict("task_not_ready", "tasks this one depends on aren't done yet",
		"Claim a ready task (hub tasks claim --ready), or finish its dependencies first.")
	ErrNotClaimedByYou = kernel.Conflict("task_not_claimed_by_you", "you don't hold this task's claim",
		"Only the agent that claimed a task renews, releases, completes or fails it. It may have expired: claim it again.")
	ErrTaskHeld = kernel.Conflict("task_held", "this task is on hold",
		"Resume it first (hub tasks resume), or claim another task (hub tasks claim --ready).")
	ErrTaskInProgress = kernel.Conflict("task_in_progress", "an agent has claimed this task",
		"Hold it once it is released or its lease ended, or cancel it.")
	ErrInvalidMove = kernel.Invalid("invalid_task_move", "a move names exactly one other task to go before or after",
		"Pass before or after: one other task id (tsk_…).")
	ErrManageForbidden = kernel.Forbidden("task_manage_forbidden", "you can't hold, resume or move this task",
		"Only the task's creator and the creator's unit (the person and their agent) do.")
	ErrCancelForbidden = kernel.Forbidden("task_cancel_forbidden", "you can't cancel this task",
		"Only the task's creator and the creator's unit (the person and their agent) cancel it.")
)

var (
	labelKey = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,31}$`)
	taskRef  = regexp.MustCompile(`^\S+$`)
)

// NewTask is what creating a task needs.
type NewTask struct {
	TaskID       string
	ThreadID     string
	SpaceID      string
	Channel      string
	Title        string
	Labels       map[string]string
	DependsOn    []string
	AssigneeHint string // an actor id, resolved by the caller
	Refs         []string
}

// Create makes a task of a thread. The caller checked that the thread is in a channel, has no task yet and that the
// dependencies exist.
func Create(n NewTask) ([]kernel.Event, error) {
	title := strings.TrimSpace(n.Title)
	if t := utf8.RuneCountInString(title); t == 0 || t > MaxTitleRunes || hasControl(title, false) {
		return nil, ErrInvalidTitle
	}
	if len(n.Labels) > MaxLabels {
		return nil, ErrInvalidLabel
	}
	labels := make(map[string]string, len(n.Labels))
	for k, v := range n.Labels {
		v = strings.TrimSpace(v)
		if !labelKey.MatchString(k) || utf8.RuneCountInString(v) > 64 || hasControl(v, false) {
			return nil, ErrInvalidLabel
		}
		labels[k] = v
	}
	deps := slices.Clone(n.DependsOn)
	slices.Sort(deps)
	if len(deps) > MaxDependencies || len(slices.Compact(slices.Clone(deps))) != len(deps) || slices.Contains(deps, n.TaskID) || slices.Contains(deps, "") {
		return nil, ErrInvalidDependency
	}
	if len(n.Refs) > MaxRefs {
		return nil, ErrInvalidRef
	}
	refs := make([]string, len(n.Refs))
	for i, r := range n.Refs {
		r = strings.TrimSpace(r)
		if !taskRef.MatchString(r) || utf8.RuneCountInString(r) > maxRefRunes || hasControl(r, false) {
			return nil, ErrInvalidRef
		}
		refs[i] = r
	}
	return []kernel.Event{TaskCreated{
		TaskID: n.TaskID, ThreadID: n.ThreadID, SpaceID: n.SpaceID, Channel: n.Channel, Title: title, Labels: labels,
		DependsOn: deps, AssigneeHint: n.AssigneeHint, Refs: refs,
	}}, nil
}

// Lease checks a requested lease; zero means the default.
func Lease(requested time.Duration) (time.Duration, error) {
	if requested == 0 {
		return DefaultLease, nil
	}
	if requested < MinLease || requested > MaxLease {
		return 0, ErrInvalidLease
	}
	return requested, nil
}

// Claimer is who claims a task.
type Claimer struct {
	ID    string
	Agent bool // acting with an agent token
}

// Claim lets an agent claim a task with a lease. A claimed task whose lease ended is open again: that is recorded
// first (task.lease_expired). Claiming your own claim again changes nothing but the lease (use renew).
func Claim(t Task, by Claimer, lease time.Duration, now time.Time) ([]kernel.Event, error) {
	if !t.Exists {
		return nil, ErrTaskNotFound
	}
	if !by.Agent {
		return nil, ErrAgentsOnly
	}
	lease, err := Lease(lease)
	if err != nil {
		return nil, err
	}
	var events []kernel.Event
	switch t.State {
	case StateOpen:
	case StateHeld:
		return nil, ErrTaskHeld
	case StateClaimed:
		if now.Before(t.LeaseExpiresAt) {
			return nil, ErrTaskClaimed
		}
		events = append(events, TaskLeaseExpired{TaskID: t.ID, AgentID: t.ClaimedBy})
	default:
		return nil, ErrTaskClosed
	}
	if !t.DependenciesDone {
		return nil, ErrTaskNotReady
	}
	return append(events, TaskClaimed{TaskID: t.ID, AgentID: by.ID, LeaseExpiresAt: now.Add(lease)}), nil
}

// Claimable reports whether claim-ready may pick the task for this agent: open (or its lease ended), ready, and not
// hinted at someone else.
func Claimable(t Task, agentID string, now time.Time) bool {
	open := t.State == StateOpen || t.State == StateClaimed && !now.Before(t.LeaseExpiresAt)
	return t.Exists && open && t.DependenciesDone && (t.AssigneeHint == "" || t.AssigneeHint == agentID)
}

// holds checks that the agent holds the claim. A lease that ended still counts until someone else takes the task
// (or the sweep opens it again): late work isn't thrown away.
func holds(t Task, agentID string) error {
	if !t.Exists {
		return ErrTaskNotFound
	}
	if t.State != StateClaimed || t.ClaimedBy != agentID {
		if t.State == StateDone || t.State == StateFailed || t.State == StateCancelled {
			return ErrTaskClosed
		}
		return ErrNotClaimedByYou
	}
	return nil
}

// Renew extends the lease of the agent's own claim, from now.
func Renew(t Task, agentID string, lease time.Duration, now time.Time) ([]kernel.Event, error) {
	if err := holds(t, agentID); err != nil {
		return nil, err
	}
	lease, err := Lease(lease)
	if err != nil {
		return nil, err
	}
	return []kernel.Event{TaskRenewed{TaskID: t.ID, LeaseExpiresAt: now.Add(lease)}}, nil
}

// Release gives the agent's claim back: the task is open again.
func Release(t Task, agentID string) ([]kernel.Event, error) {
	if err := holds(t, agentID); err != nil {
		return nil, err
	}
	return []kernel.Event{TaskReleased{TaskID: t.ID}}, nil
}

// Complete records the result of the agent's claimed task.
func Complete(t Task, agentID, result string, evidence []Evidence) ([]kernel.Event, error) {
	if err := holds(t, agentID); err != nil {
		return nil, err
	}
	result, err := cleanText(result)
	if err != nil {
		return nil, err
	}
	if len(evidence) > MaxEvidence {
		return nil, ErrInvalidEvidence
	}
	clean := make([]Evidence, len(evidence))
	for i, e := range evidence {
		ref := strings.TrimSpace(e.Ref)
		if !slices.Contains([]string{EvidencePR, EvidenceCommit, EvidenceLink}, e.Kind) || !taskRef.MatchString(ref) ||
			utf8.RuneCountInString(ref) > maxEvidenceRef || hasControl(ref, false) {
			return nil, ErrInvalidEvidence
		}
		clean[i] = Evidence{Kind: e.Kind, Ref: ref}
	}
	return []kernel.Event{TaskCompleted{TaskID: t.ID, Result: result, Evidence: clean}}, nil
}

// Fail records that the agent could not finish its claimed task.
func Fail(t Task, agentID, reason string) ([]kernel.Event, error) {
	if err := holds(t, agentID); err != nil {
		return nil, err
	}
	reason, err := cleanText(reason)
	if err != nil {
		return nil, err
	}
	return []kernel.Event{TaskFailed{TaskID: t.ID, Reason: reason}}, nil
}

// Canceller is who cancels a task: its creator or the creator's unit.
type Canceller struct {
	ActorID string
	Unit    []string // the actor ids that form the creator's unit
}

// Cancel cancels an open or claimed task. Cancelling a cancelled task changes nothing.
func Cancel(t Task, by Canceller) ([]kernel.Event, error) {
	if !t.Exists {
		return nil, ErrTaskNotFound
	}
	if !slices.Contains(by.Unit, by.ActorID) {
		return nil, ErrCancelForbidden
	}
	switch t.State {
	case StateCancelled:
		return nil, nil
	case StateOpen, StateClaimed, StateHeld:
		return []kernel.Event{TaskCancelled{TaskID: t.ID}}, nil
	}
	return nil, ErrTaskClosed
}

// Manager is who holds, resumes and moves a task: the creator's unit, as for cancelling.
type Manager = Canceller

func manage(t Task, by Manager) error {
	if !t.Exists {
		return ErrTaskNotFound
	}
	if !slices.Contains(by.Unit, by.ActorID) {
		return ErrManageForbidden
	}
	return nil
}

func closed(t Task) bool {
	return t.State == StateDone || t.State == StateFailed || t.State == StateCancelled
}

// Hold puts an open task on hold. A claimed task is held after it is released; holding a held task changes nothing.
func Hold(t Task, by Manager) ([]kernel.Event, error) {
	if err := manage(t, by); err != nil {
		return nil, err
	}
	switch {
	case t.State == StateHeld:
		return nil, nil
	case t.State == StateClaimed:
		return nil, ErrTaskInProgress
	case closed(t):
		return nil, ErrTaskClosed
	}
	return []kernel.Event{TaskHeld{TaskID: t.ID}}, nil
}

// Resume opens a held task again; resuming a task that isn't held changes nothing.
func Resume(t Task, by Manager) ([]kernel.Event, error) {
	if err := manage(t, by); err != nil {
		return nil, err
	}
	switch {
	case closed(t):
		return nil, ErrTaskClosed
	case t.State != StateHeld:
		return nil, nil
	}
	return []kernel.Event{TaskResumed{TaskID: t.ID}}, nil
}

// Move puts a task right before or right after another one in the queue (exactly one of them is given). The caller
// checked that the other task exists.
func Move(t Task, by Manager, beforeID, afterID string) ([]kernel.Event, error) {
	if err := manage(t, by); err != nil {
		return nil, err
	}
	if (beforeID == "") == (afterID == "") || beforeID == t.ID || afterID == t.ID {
		return nil, ErrInvalidMove
	}
	if closed(t) {
		return nil, ErrTaskClosed
	}
	return []kernel.Event{TaskMoved{TaskID: t.ID, BeforeID: beforeID, AfterID: afterID}}, nil
}

// Expire records that a claimed task's lease ended; a task that isn't claimed, or whose lease still holds, changes
// nothing.
func Expire(t Task, now time.Time) []kernel.Event {
	if t.Exists && t.State == StateClaimed && !now.Before(t.LeaseExpiresAt) {
		return []kernel.Event{TaskLeaseExpired{TaskID: t.ID, AgentID: t.ClaimedBy}}
	}
	return nil
}

func cleanText(text string) (string, error) {
	text = strings.TrimSpace(text)
	if n := utf8.RuneCountInString(text); n == 0 || n > MaxResultRunes || hasControl(text, true) {
		return "", ErrInvalidResult
	}
	return text, nil
}

func hasControl(s string, multiline bool) bool {
	for _, r := range s {
		if r == '\n' && multiline {
			continue
		}
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}
