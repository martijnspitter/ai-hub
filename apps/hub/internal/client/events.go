package client

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// Hand-written reader for the event stream (GET /v1/events): the generated StreamEventsWithResponse reads the
// whole body, which never ends.

// ErrStreamEnded is returned when the hub closes the event stream (e.g. it restarts). Resume from the last seq.
var ErrStreamEnded = errors.New("the hub closed the event stream")

// ProblemError is an API problem returned instead of a stream.
type ProblemError struct {
	Status  int
	Problem *Problem // nil if the body wasn't a problem
}

func (e *ProblemError) Error() string {
	if e.Problem == nil {
		return fmt.Sprintf("unexpected response status %d", e.Status)
	}
	return e.Problem.Title + " (" + e.Problem.Code + ")"
}

// maxEventLine bounds one SSE line (an Event as JSON; message bodies are at most 10,000 characters).
const maxEventLine = 4 << 20

// FollowEvents streams the events after seq and calls fn for each, in seq order, until ctx ends, the stream
// breaks (ErrStreamEnded or a read error) or fn returns an error. Non-200 answers are a *ProblemError.
func FollowEvents(ctx context.Context, c ClientInterface, after int64, fn func(Event) error) error {
	resp, err := c.StreamEvents(ctx, &StreamEventsParams{After: &after})
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		parsed, err := ParseStreamEventsResponse(resp)
		if err != nil {
			return &ProblemError{Status: resp.StatusCode}
		}
		return &ProblemError{Status: resp.StatusCode, Problem: parsed.ApplicationproblemJSONDefault}
	}
	defer func() { _ = resp.Body.Close() }()

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 64<<10), maxEventLine)
	var data bytes.Buffer
	for scanner.Scan() {
		line := scanner.Bytes()
		switch {
		case len(line) == 0: // end of an event
			if data.Len() == 0 {
				continue
			}
			var e Event
			if err := json.Unmarshal(data.Bytes(), &e); err != nil {
				return fmt.Errorf("decode event: %w", err)
			}
			data.Reset()
			if err := fn(e); err != nil {
				return err
			}
		case line[0] == ':': // comment (heartbeat)
		default:
			// id: and event: repeat what the Event carries (seq, type); only data: is needed.
			field, value, _ := bytes.Cut(line, []byte(":"))
			value = bytes.TrimPrefix(value, []byte(" "))
			if string(field) == "data" {
				if data.Len() > 0 {
					data.WriteByte('\n')
				}
				data.Write(value)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return ErrStreamEnded
}
