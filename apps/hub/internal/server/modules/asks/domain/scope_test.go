package domain

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

func TestScopeKindOffersOnlyWhatMayBeAsked(t *testing.T) {
	for _, kind := range ScopeKinds {
		if err := ScopeKind(kind); err != nil {
			t.Errorf("%s should be askable: %v", kind, err)
		}
	}
	for _, kind := range []string{"administer_tokens", "administer_runners", "create_token", "answer_ask", "act_as_owner", "everything", "always", ""} {
		if err := ScopeKind(kind); !errors.Is(err, ErrScopeNotAskable) {
			t.Errorf("%q must never be on offer: %v", kind, err)
		}
	}
	if err := ScopeKind("read_channel"); !errors.Is(err, ErrScopeNotNeeded) {
		t.Errorf("read_channel is dropped (Amendment 1): %v", err)
	}
}

func TestScopeDurationHasNoAlways(t *testing.T) {
	for in, want := range map[string]string{"": ScopeTurn, "turn": ScopeTurn, "thread_24h": ScopeThread24h} {
		if got, err := ScopeDuration(in); err != nil || got != want {
			t.Errorf("%q: %q %v", in, got, err)
		}
	}
	for _, in := range []string{"always", "forever", "7d", "thread"} {
		if _, err := ScopeDuration(in); err == nil {
			t.Errorf("%q must be refused", in)
		}
	}
}

func TestScopeReason(t *testing.T) {
	if _, err := ScopeReason("  \n "); err == nil {
		t.Error("a reason is needed")
	}
	if _, err := ScopeReason(strings.Repeat("x", MaxScopeReason+1)); err == nil {
		t.Error("a reason is at most 500 characters")
	}
	if got, err := ScopeReason("  why  "); err != nil || got != "why" {
		t.Errorf("trimmed: %q %v", got, err)
	}
}

func TestOneLineMakesUntrustedTextSafe(t *testing.T) {
	got := OneLine("Carol\u202e  says\n\nhi\u200b\x1b", 100)
	if got != "Carol says hi" {
		t.Errorf("control and bidi control characters go, whitespace runs become one space: %q", got)
	}
	if got := OneLine(strings.Repeat("é", 50), 10); len([]rune(got)) != 10 || !strings.HasSuffix(got, "…") {
		t.Errorf("cut to the width: %q", got)
	}
}

func scopeRequest() ScopeRequest {
	return ScopeRequest{
		Exists: true, ID: "scp_1", AgentID: "agt_a", OwnerID: "usr_anna", SessionID: "ses_1", ThreadID: "msg_1", HoldSeq: 7,
		Kind: ScopeReadThread, Target: "msg_9", State: ScopeOpen,
	}
}

func TestDecideScope(t *testing.T) {
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	granted := func(answer string) ScopeGrantedEvent {
		t.Helper()
		ev, err := DecideScope(scopeRequest(), "usr_anna", answer, "sgr_1", false, now)
		if err != nil {
			t.Fatalf("%s: %v", answer, err)
		}
		return ev.(ScopeGrantedEvent)
	}
	turn := granted(ScopeOptionTurn)
	if turn.Duration != ScopeTurn || turn.HoldSeq != 7 || turn.Target != "msg_9" || turn.SessionID != "ses_1" || turn.OwnerID != "usr_anna" {
		t.Errorf("a turn grant is bound to the hold it was asked in: %+v", turn)
	}
	day := granted(ScopeOptionDay)
	if day.Duration != ScopeThread24h || !day.ExpiresAt.Equal(now.Add(24*time.Hour)) || !turn.ExpiresAt.Equal(now.Add(24*time.Hour)) {
		t.Errorf("a grant never lasts past 24 h: %+v %+v", turn, day)
	}
	if ev, err := DecideScope(scopeRequest(), "usr_anna", ScopeOptionDeny, "sgr_1", false, now); err != nil || ev.(ScopeDeniedEvent).DeniedBy != "usr_anna" {
		t.Errorf("deny: %v %v", ev, err)
	}
}

func TestDecideScopeRefusals(t *testing.T) {
	now := time.Now()
	closed := scopeRequest()
	closed.State = ScopeDenied
	for name, tc := range map[string]struct {
		r        ScopeRequest
		owner    string
		turnOver bool
		want     *kernel.Error
	}{
		"nobody but the owner":  {scopeRequest(), "usr_bob", false, ErrNotAsked},
		"not twice":             {closed, "usr_anna", false, errAnswered},
		"not after the turn":    {scopeRequest(), "usr_anna", true, ErrScopeTurnOver},
		"not for an unknown id": {ScopeRequest{}, "usr_anna", false, ErrScopeNotFound},
	} {
		if _, err := DecideScope(tc.r, tc.owner, ScopeOptionTurn, "sgr_1", tc.turnOver, now); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestScopeStateNow(t *testing.T) {
	for _, tc := range []struct {
		state                            string
		turnOver, askExpired, grantEnded bool
		want                             string
	}{
		{ScopeOpen, false, false, false, ScopeOpen},
		{ScopeOpen, true, false, false, ScopeExpired},
		{ScopeOpen, false, true, false, ScopeExpired},
		{ScopeGranted, true, false, false, ScopeGranted}, // the caller says when the grant ended
		{ScopeGranted, false, false, true, ScopeExpired},
		{ScopeDenied, true, true, true, ScopeDenied},
	} {
		if got := ScopeStateNow(tc.state, tc.turnOver, tc.askExpired, tc.grantEnded); got != tc.want {
			t.Errorf("%+v: %s", tc, got)
		}
	}
}
