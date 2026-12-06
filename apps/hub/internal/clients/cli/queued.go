package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// stateQueuedBehindTurn is what `--json` says of an agent that is in a turn in the thread and reads the message next (#367).
const stateQueuedBehindTurn = "queued_behind_turn"

// queuedAgent is an agent that is in a turn in the thread while the message just written waits for its next one.
type queuedAgent struct {
	Agent string    `json:"agent"` // handle
	Name  string    `json:"name"`
	State string    `json:"state"`
	Since time.Time `json:"since"` // when its turn began
}

// agentsBehindTurn asks the thread's activity which agents have the message queued behind their turn. It is a courtesy
// to the sender: a failed read (a session token may not read the activity, the hub may be old) says nothing.
func agentsBehindTurn(ctx context.Context, s *session, thread, messageID string) []queuedAgent {
	r, err := s.api.GetThreadActivityWithResponse(ctx, thread)
	if err != nil || r.JSON200 == nil {
		return nil
	}
	var out []queuedAgent
	for _, a := range r.JSON200.Agents {
		if a.QueuedMessageIds != nil && slices.Contains(*a.QueuedMessageIds, messageID) {
			out = append(out, queuedAgent{Agent: a.Agent.Handle, Name: a.Agent.DisplayName, State: stateQueuedBehindTurn, Since: a.Since})
		}
	}
	return out
}

// writeQueued says, for each agent in a turn, that it reads the message next. The names come from the hub: the
// command's stdout is sanitized as a whole (termsafe).
func writeQueued(w io.Writer, agents []queuedAgent, now time.Time) error {
	for _, a := range agents {
		if _, err := fmt.Fprintf(w, "%s is in a turn in this thread (%s); it reads your message next.\n", a.Name, turnLength(now.Sub(a.Since))); err != nil {
			return err
		}
	}
	return nil
}

func turnLength(d time.Duration) string {
	m := int(d.Minutes())
	switch {
	case m < 1:
		return "under a minute"
	case m < 60:
		return fmt.Sprintf("%d min", m)
	}
	return fmt.Sprintf("%d h %d min", m/60, m%60)
}

// withAgents is the message as JSON with the agents it waits behind added (#367); the message alone when none.
func withAgents(m client.Message, agents []queuedAgent) (any, error) {
	if len(agents) == 0 {
		return m, nil
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	out["agents"] = agents
	return out, nil
}
