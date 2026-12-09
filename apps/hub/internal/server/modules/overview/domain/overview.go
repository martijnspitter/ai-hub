// Package domain holds the rules of a thread's Overview (#548, glossary: Overview): the one summary of where a thread
// stands, kept current by its agents. Pure: no IO.
package domain

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/cards"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// TypeOverviewUpdated is the event an agent's update of an Overview records.
const TypeOverviewUpdated = "thread.overview_updated"

// Statuses of an Overview. An agent states one; the hub derives the one shown (EffectiveStatus).
const (
	StatusRunning = "running"
	StatusWaiting = "waiting"
	StatusBlocked = "blocked"
	StatusDone    = "done"
	StatusIdle    = "idle"
)

// Statuses lists them, in the order the spec does.
var Statuses = []string{StatusRunning, StatusWaiting, StatusBlocked, StatusDone, StatusIdle}

// States of an open point and of a step.
var (
	PointStates = []string{"open", "in_progress", "done", "stuck"}
	StepStates  = []string{"pending", "working", "blocked", "done", "failed"}
)

// Limits, as in the spec.
const (
	MaxGoal      = 300
	MaxDecisions = 20
	MaxPoints    = 20
	MaxSteps     = 20
	MaxText      = 300
	MaxStepTitle = 200
	MaxID        = 100
)

// Decision is something decided, and the message where.
type Decision struct {
	Text      string `json:"text"`
	MessageID string `json:"message_id,omitempty"`
}

// OpenPoint is something still open (or that was), with who has it.
type OpenPoint struct {
	Text    string `json:"text"`
	State   string `json:"state"`
	OwnerID string `json:"owner_id,omitempty"`
}

// Step is one step of the work and its state.
type Step struct {
	Title string `json:"title"`
	State string `json:"state"`
}

// OverviewUpdated records that an agent changed fields of a thread's Overview: only the changed ones are set (a field
// set to an empty value was cleared). Version is the Overview's version after the update, UpdatedBy who made it.
type OverviewUpdated struct {
	ThreadID   string       `json:"thread_id"`
	Version    int          `json:"version"`
	UpdatedBy  string       `json:"updated_by"`
	Status     *string      `json:"status,omitempty"`
	Goal       *string      `json:"goal,omitempty"`
	Decisions  *[]Decision  `json:"decisions,omitempty"`
	OpenPoints *[]OpenPoint `json:"open_points,omitempty"`
	Steps      *[]Step      `json:"steps,omitempty"`
}

// EventType implements kernel.Event.
func (OverviewUpdated) EventType() string { return TypeOverviewUpdated }

// Subject is the thread, like its messages' events.
func (e OverviewUpdated) Subject() string { return "thread:" + e.ThreadID }

// Overview is the stored state of a thread's Overview; Version 0 is a thread that has none yet.
type Overview struct {
	ThreadID   string
	Version    int
	Status     string
	Goal       string
	Decisions  []Decision
	OpenPoints []OpenPoint
	Steps      []Step
}

// Change is what an update sets; nil fields stay as they are, an empty list or text clears.
type Change struct {
	Status     *string
	Goal       *string
	Decisions  *[]Decision
	OpenPoints *[]OpenPoint
	Steps      *[]Step
}

// Errors.
var (
	ErrAgentOnly = kernel.Forbidden("agent_only", "only agents update a thread's Overview",
		"Ask an agent to update it (for instance in the thread), or run hub overview set with an agent token.")
	ErrVersionMismatch = kernel.PreconditionFailed("overview_version_mismatch", "the Overview changed since you read it",
		"Read it again (hub overview <thread>) and retry with its current version in If-Match.")
	ErrEmptyUpdate = kernel.Invalid("empty_overview_update", "the update sets nothing",
		"Pass at least one of status, goal, decisions, open_points or steps.")
)

func invalid(field, msg string) error {
	return kernel.Invalid("invalid_overview", field+": "+msg, "Check the field against the spec (PATCH /v1/threads/{thread_id}/overview) and send it again.")
}

func text(field, v string, minRunes, maxRunes int) error {
	n := utf8.RuneCountInString(v)
	if n < minRunes || n > maxRunes {
		return invalid(field, "must be "+strconv.Itoa(minRunes)+" to "+strconv.Itoa(maxRunes)+" characters")
	}
	for _, r := range v {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) { // control and bidi control characters reach terminals and agents (#116)
			return invalid(field, "must not hold control characters")
		}
	}
	return nil
}

// Validate checks the change against the limits and states of the spec.
func (c Change) Validate() error {
	if c.Status != nil && !slices.Contains(Statuses, *c.Status) {
		return invalid("status", "must be one of "+strings.Join(Statuses, ", "))
	}
	if c.Goal != nil {
		if err := text("goal", *c.Goal, 0, MaxGoal); err != nil {
			return err
		}
	}
	for _, check := range []func() error{c.validateDecisions, c.validateOpenPoints, c.validateSteps} {
		if err := check(); err != nil {
			return err
		}
	}
	return nil
}

func (c Change) validateDecisions() error {
	if c.Decisions == nil {
		return nil
	}
	if len(*c.Decisions) > MaxDecisions {
		return invalid("decisions", "at most "+strconv.Itoa(MaxDecisions))
	}
	for _, d := range *c.Decisions {
		if err := text("decisions.text", d.Text, 1, MaxText); err != nil {
			return err
		}
		if d.MessageID != "" {
			if err := text("decisions.message_id", d.MessageID, 1, MaxID); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c Change) validateOpenPoints() error {
	if c.OpenPoints == nil {
		return nil
	}
	if len(*c.OpenPoints) > MaxPoints {
		return invalid("open_points", "at most "+strconv.Itoa(MaxPoints))
	}
	for _, p := range *c.OpenPoints {
		if err := text("open_points.text", p.Text, 1, MaxText); err != nil {
			return err
		}
		if !slices.Contains(PointStates, p.State) {
			return invalid("open_points.state", "must be one of "+strings.Join(PointStates, ", "))
		}
		if p.OwnerID != "" {
			if err := text("open_points.owner_id", p.OwnerID, 1, MaxID); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c Change) validateSteps() error {
	if c.Steps == nil {
		return nil
	}
	if len(*c.Steps) > MaxSteps {
		return invalid("steps", "at most "+strconv.Itoa(MaxSteps))
	}
	for _, s := range *c.Steps {
		if err := text("steps.title", s.Title, 1, MaxStepTitle); err != nil {
			return err
		}
		if !slices.Contains(StepStates, s.State) {
			return invalid("steps.state", "must be one of "+strings.Join(StepStates, ", "))
		}
	}
	return nil
}

// Fields names the fields c sets, in the spec's order.
func (c Change) Fields() []string {
	var out []string
	for _, f := range []struct {
		name string
		set  bool
	}{{"status", c.Status != nil}, {"goal", c.Goal != nil}, {"decisions", c.Decisions != nil}, {"open_points", c.OpenPoints != nil}, {"steps", c.Steps != nil}} {
		if f.set {
			out = append(out, f.name)
		}
	}
	return out
}

// Diff keeps of c only what differs from cur, so an update records what changed and a repeat records nothing.
func (c Change) Diff(cur Overview) Change {
	var out Change
	if c.Status != nil && *c.Status != cur.status() {
		out.Status = c.Status
	}
	if c.Goal != nil && *c.Goal != cur.Goal {
		out.Goal = c.Goal
	}
	if c.Decisions != nil && !slices.Equal(*c.Decisions, cur.Decisions) {
		out.Decisions = c.Decisions
	}
	if c.OpenPoints != nil && !slices.Equal(*c.OpenPoints, cur.OpenPoints) {
		out.OpenPoints = c.OpenPoints
	}
	if c.Steps != nil && !slices.Equal(*c.Steps, cur.Steps) {
		out.Steps = c.Steps
	}
	return out
}

func (o Overview) status() string {
	if o.Status == "" {
		return StatusIdle
	}
	return o.Status
}

// Apply returns cur with the changed fields of e set and its version.
func Apply(cur Overview, e OverviewUpdated) Overview {
	cur.ThreadID, cur.Version = e.ThreadID, e.Version
	if cur.Status == "" {
		cur.Status = StatusIdle
	}
	if e.Status != nil {
		cur.Status = *e.Status
	}
	if e.Goal != nil {
		cur.Goal = *e.Goal
	}
	if e.Decisions != nil {
		cur.Decisions = *e.Decisions
	}
	if e.OpenPoints != nil {
		cur.OpenPoints = *e.OpenPoints
	}
	if e.Steps != nil {
		cur.Steps = *e.Steps
	}
	return cur
}

// Update decides an agent's update of the thread's Overview; ifMatch must be its current version. A change that
// changes nothing records nothing.
func Update(cur Overview, threadID string, c Change, ifMatch int, actorID string) ([]kernel.Event, error) {
	if len(c.Fields()) == 0 {
		return nil, ErrEmptyUpdate
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if ifMatch != cur.Version {
		return nil, ErrVersionMismatch
	}
	return record(cur, threadID, c, actorID), nil
}

// record is the event for the part of c that differs from cur (none when nothing does).
func record(cur Overview, threadID string, c Change, actorID string) []kernel.Event {
	d := c.Diff(cur)
	if len(d.Fields()) == 0 {
		return nil
	}
	return []kernel.Event{OverviewUpdated{
		ThreadID: threadID, Version: cur.Version + 1, UpdatedBy: actorID,
		Status: d.Status, Goal: d.Goal, Decisions: d.Decisions, OpenPoints: d.OpenPoints, Steps: d.Steps,
	}}
}

// Legacy applies a status@1 card posted in a message (deprecated, #548) as an update by the message's author: the
// card is the whole picture it had, so its state, goal (the title when it has none), steps, decisions and open points
// replace the Overview's. A card that changes nothing records nothing. Pure and deterministic: the projector replays
// historical cards through it, so a rebuild gives the same Overview.
func Legacy(cur Overview, threadID string, card cards.StatusV1, actorID string) []kernel.Event {
	var c Change
	status := map[string]string{"working": StatusRunning, "blocked": StatusBlocked, "done": StatusDone, "failed": StatusBlocked}[card.State]
	if status != "" {
		c.Status = &status
	}
	goal := card.Goal
	if goal == "" {
		goal = card.Title
	}
	c.Goal = &goal
	decisions := make([]Decision, len(card.Decisions))
	for i, d := range card.Decisions {
		decisions[i] = Decision{Text: d.Text, MessageID: d.MessageID}
	}
	c.Decisions = &decisions
	points := make([]OpenPoint, len(card.OpenPoints))
	for i, p := range card.OpenPoints {
		points[i] = OpenPoint{Text: p.Text, State: p.State}
		if p.Owner != nil {
			points[i].OwnerID = p.Owner.ID
		}
	}
	c.OpenPoints = &points
	steps := make([]Step, len(card.Steps))
	for i, s := range card.Steps {
		steps[i] = Step{Title: s.Title, State: s.State}
	}
	c.Steps = &steps
	return record(cur, threadID, c, actorID)
}

// EffectiveStatus is the status the Overview shows. The hub owns the facts and the agent the judgments:
// done (the agent said so, or the thread is closed or archived) beats blocked (the agent said so), which beats
// waiting (an open ask or handoff on a person), which beats running (an agent's turn runs in the thread); else idle.
func EffectiveStatus(agentStatus, threadState string, waiting, running bool) string {
	switch {
	case agentStatus == StatusDone, threadState == "closed", threadState == "archived":
		return StatusDone
	case agentStatus == StatusBlocked:
		return StatusBlocked
	case waiting:
		return StatusWaiting
	case running:
		return StatusRunning
	}
	return StatusIdle
}
