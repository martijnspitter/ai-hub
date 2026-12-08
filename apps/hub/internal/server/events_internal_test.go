package server

import (
	"context"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
)

// allowScope is a visibility hook that lets one scope through.
type allowScope string

func (s allowScope) Visible(_ context.Context, _ auth.Actor, scope string) (bool, error) {
	return scope == string(s), nil
}

func TestVisibleDeliversOrgEventsAndWhatTheVisibilityHookAllows(t *testing.T) {
	t.Parallel()
	batch := []eventstore.Recorded{
		{Seq: 1, Scope: "org"}, {Seq: 2, Scope: "space:spc_a"}, {Seq: 3, Scope: "space:spc_b"}, {Seq: 4, Scope: "space:spc_a"},
	}
	seqs := func(h *eventHandlers) []int64 {
		t.Helper()
		got, err := h.visible(context.Background(), auth.Actor{ID: "usr_anna"}, batch)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]int64, len(got))
		for i, e := range got {
			out[i] = e.Seq
		}
		return out
	}
	if got := seqs(&eventHandlers{}); len(got) != 1 || got[0] != 1 {
		t.Fatalf("without a hook: %v, want only the org event", got)
	}
	if got := seqs(&eventHandlers{visibility: allowScope("space:spc_a")}); len(got) != 3 || got[1] != 2 || got[2] != 4 {
		t.Fatalf("with a hook: %v, want [1 2 4]", got)
	}
}
