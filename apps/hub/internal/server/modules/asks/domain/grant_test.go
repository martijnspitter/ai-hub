package domain

import (
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/platform/kernel/kerneltest"
)

func TestGrantFor(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	grant := Grant{Exists: true, ID: "wgr_1", AgentID: annaAgent, OwnerID: anna, ThreadID: "msg_1", SenderID: bob, ExpiresAt: now.Add(time.Hour)}
	revoked := grant
	revoked.Revoked = true
	for _, tc := range []struct {
		name                  string
		grants                []Grant
		agent, thread, sender string
		at                    time.Time
		want                  bool
	}{
		{"the approved sender in the thread", []Grant{grant}, annaAgent, "msg_1", bob, now, true},
		{"only the approved sender: someone else in the thread is asked", []Grant{grant}, annaAgent, "msg_1", carol, now, false},
		{"only that thread", []Grant{grant}, annaAgent, "msg_9", bob, now, false},
		{"only that agent", []Grant{grant}, bobAgent, "msg_1", bob, now, false},
		{"until it expires", []Grant{grant}, annaAgent, "msg_1", bob, now.Add(time.Hour), false},
		{"or is revoked", []Grant{revoked}, annaAgent, "msg_1", bob, now, false},
		{"any grant that covers it", []Grant{revoked, grant}, annaAgent, "msg_1", bob, now, true},
	} {
		if _, ok := GrantFor(tc.grants, tc.agent, tc.thread, tc.sender, tc.at); ok != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, ok, tc.want)
		}
	}
}

func TestGrantThread(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	wake := WakeContext{AgentID: annaAgent, Mode: ModeTalk, ItemID: "inb_1", ThreadID: "msg_1", TriggerAuthorID: bob}
	answered := AskAnswered{AskID: askID, MessageID: question, Answer: AnswerApproveThread, AnsweredBy: anna}
	got, ok := GrantThread(answered, wake, "wgr_1", anna, now)
	want := GrantCreated{GrantID: "wgr_1", AgentID: annaAgent, OwnerID: anna, ThreadID: "msg_1", SenderID: bob, AskID: askID, ExpiresAt: now.Add(24 * time.Hour)}
	if !ok || got != want {
		t.Fatalf("approve for this thread: %+v %v", got, ok)
	}
	for _, answer := range []string{AnswerApprove, AnswerDeny} {
		answered.Answer = answer
		if _, ok := GrantThread(answered, wake, "wgr_1", anna, now); ok {
			t.Errorf("%s makes a grant", answer)
		}
	}
	answered.Answer, wake.Mode = AnswerApproveThread, ModeWork
	if _, ok := GrantThread(answered, wake, "wgr_1", anna, now); ok {
		t.Error("a work wake ask makes a grant")
	}
}

func TestRevokeGrant(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	grant := Grant{Exists: true, ID: "wgr_1", AgentID: annaAgent, OwnerID: anna, ThreadID: "msg_1", SenderID: bob, ExpiresAt: now.Add(time.Hour)}
	revoke := func(g Grant, owner string, at time.Time) func(Grant) ([]kernel.Event, error) {
		return func(Grant) ([]kernel.Event, error) { return RevokeGrant(g, owner, at) }
	}
	kerneltest.Given(t, grant, nil).When(revoke(grant, anna, now)).Then(GrantRevoked{GrantID: "wgr_1", AgentID: annaAgent, OwnerID: anna})
	kerneltest.Given(t, grant, nil).When(revoke(grant, bob, now)).ThenError("wake_grant_not_found")
	kerneltest.Given(t, grant, nil).When(revoke(Grant{}, anna, now)).ThenError("wake_grant_not_found")
	revoked := grant
	revoked.Revoked = true
	kerneltest.Given(t, grant, nil).When(revoke(revoked, anna, now)).Then()
	kerneltest.Given(t, grant, nil).When(revoke(grant, anna, now.Add(time.Hour))).Then()
}
