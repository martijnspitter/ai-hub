package eventstore

import (
	"encoding/json"
	"fmt"
	"regexp"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// SystemActor authors events produced by policies and the hub itself.
const SystemActor = "system"

// Via records how an event was written (provenance, ADR-0005).
type Via struct {
	Credential    string `json:"credential,omitempty"` // the kind of token the command came with: person or agent (ADR-0027)
	SessionID     string `json:"session_id,omitempty"`
	RunnerID      string `json:"runner_id,omitempty"`
	IntegrationID string `json:"integration_id,omitempty"`
	Harness       string `json:"harness,omitempty"`
	Model         string `json:"model,omitempty"`
	Label         string `json:"label,omitempty"`
	Mode          string `json:"mode,omitempty"` // talk or work: the mode of the session the write came from, decided by the hub from its own record of the session (#184), never by the client
	Repo          string `json:"repo,omitempty"` // the repo the session works in, as the client reported it (Hub-Repo, #139)
}

// NewEvent is an event a command wants to append.
type NewEvent struct {
	Subject string // aggregate, e.g. "thread:msg_…"
	Scope   string // visibility scope: "org", "space:spc_…", "actor:usr_…"
	Data    kernel.Event
}

// Recorded is a stored event.
type Recorded struct {
	Seq           int64
	ID            string
	Type          string
	Version       int
	OccurredAt    time.Time
	ActorID       string
	Via           Via
	Subject       string
	Scope         string
	CausationID   string
	CorrelationID string
	Payload       json.RawMessage
}

// Decode unmarshals the payload into v.
func (r Recorded) Decode(v any) error {
	if err := json.Unmarshal(r.Payload, v); err != nil {
		return fmt.Errorf("decode %s (seq %d): %w", r.Type, r.Seq, err)
	}
	return nil
}

var eventType = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`)

func (e NewEvent) validate() error {
	switch {
	case e.Data == nil:
		return fmt.Errorf("eventstore: event without data")
	case !eventType.MatchString(e.Data.EventType()):
		return fmt.Errorf("eventstore: invalid event type %q (want dotted snake_case, e.g. message.posted)", e.Data.EventType())
	case e.Subject == "":
		return fmt.Errorf("eventstore: %s without subject", e.Data.EventType())
	case e.Scope == "":
		return fmt.Errorf("eventstore: %s without scope", e.Data.EventType())
	}
	return nil
}
