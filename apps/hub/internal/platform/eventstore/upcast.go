package eventstore

import (
	"encoding/json"
	"fmt"
)

// Upcaster turns the payload of one event type from version From into version From+1. The log is never rewritten:
// old events are upcast every time they are read, so an upcaster must be pure and deterministic.
//
// The upcasters registered for a type form its version chain, starting at version 1 (1→2, 2→3, …), and the end of
// the chain is the type's current version: the only version that may be written, and the only one projectors,
// reactors and the event stream ever see. A type without upcasters is at version 1.
type Upcaster struct {
	Type   string // e.g. "message.posted"
	From   int    // the version this upcaster reads; it returns version From+1
	Upcast func(payload json.RawMessage) (json.RawMessage, error)
}

// versions is the registry of event versions: each type's upcasters, by the version they read.
type versions map[string][]Upcaster

func newVersions(upcasters []Upcaster) (versions, error) {
	byType := map[string]map[int]Upcaster{}
	for _, u := range upcasters {
		switch {
		case !eventType.MatchString(u.Type):
			return nil, fmt.Errorf("upcaster for invalid event type %q", u.Type)
		case u.From < 1:
			return nil, fmt.Errorf("upcaster for %s from version %d: versions start at 1", u.Type, u.From)
		case u.Upcast == nil:
			return nil, fmt.Errorf("upcaster for %s from version %d has no Upcast func", u.Type, u.From)
		}
		if byType[u.Type] == nil {
			byType[u.Type] = map[int]Upcaster{}
		}
		if _, dup := byType[u.Type][u.From]; dup {
			return nil, fmt.Errorf("two upcasters for %s from version %d", u.Type, u.From)
		}
		byType[u.Type][u.From] = u
	}
	out := versions{}
	for typ, steps := range byType {
		chain := make([]Upcaster, len(steps))
		for from := 1; from <= len(steps); from++ {
			u, ok := steps[from]
			if !ok {
				return nil, fmt.Errorf("upcasters for %s skip version %d: register one per version, starting at 1", typ, from)
			}
			chain[from-1] = u
		}
		out[typ] = chain
	}
	return out, nil
}

// current is the version of typ that is written and read.
func (v versions) current(typ string) int { return len(v[typ]) + 1 }

// upcast brings a stored event to its type's current version.
func (v versions) upcast(r *Recorded) error {
	current := v.current(r.Type)
	if r.Version > current {
		return fmt.Errorf("%s (seq %d) is version %d, but this hub knows versions up to %d: run a newer hub",
			r.Type, r.Seq, r.Version, current)
	}
	if r.Version < 1 {
		return fmt.Errorf("%s (seq %d) has invalid version %d", r.Type, r.Seq, r.Version)
	}
	for r.Version < current {
		payload, err := v[r.Type][r.Version-1].Upcast(r.Payload)
		if err != nil {
			return fmt.Errorf("upcast %s (seq %d) from version %d: %w", r.Type, r.Seq, r.Version, err)
		}
		r.Payload = payload
		r.Version++
	}
	return nil
}
