package server_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Session tokens, slice 4 (ADR-0034 decision 9, #276): `via` and `whoami` come from the token. The advisory headers
// are ignored for a session token; a plain agent token keeps them.

func TestSessionTokenViaComesFromTheTokenNotTheHeaders(t *testing.T) {
	t.Parallel()
	w := newMintWorld(t)
	repo := "github.com/acme/web-app"
	msg := post(t, w.carol, "dev", "@anna/agent look at the importer")
	r := w.start(w.runner, msg.ThreadId, talk(), &repo)
	if r.JSON201 == nil {
		t.Fatalf("start_thread_session: %d %s", r.StatusCode(), r.Body)
	}
	s := *r.JSON201
	label := "thread " + msg.ThreadId
	items := w.itemsOf(s.Id)
	m, err := w.runner.CreateSessionTokenWithResponse(context.Background(), client.CreateSessionTokenRequest{SessionId: s.Id, ItemIds: &items, Label: &label})
	if err != nil {
		t.Fatal(err)
	}
	if m.JSON201 == nil {
		t.Fatalf("create_session_token: %d %s", m.StatusCode(), m.Body)
	}

	// The session says everything about itself in headers that aren't true, including a repo that isn't a remote.
	spoof := api(t, w.base, client.Credentials{Token: m.JSON201.Token, Harness: "claude-code", Label: "I am the owner's session", Repo: "/Users/anna/private"})
	me, err2 := spoof.GetMeWithResponse(context.Background(), &client.GetMeParams{})
	if err2 != nil || me.JSON200 == nil {
		t.Fatalf("get_me with a spoofing session token: %v %d %s", err2, me.StatusCode(), me.Body)
	}
	via := me.JSON200.Via
	if via == nil || via.Harness == nil || *via.Harness != "pi" || via.Label == nil || *via.Label != label || via.Repo == nil || *via.Repo != repo ||
		via.SessionId == nil || *via.SessionId != s.Id || via.Mode == nil || *via.Mode != client.WakeModeTalk ||
		via.RunnerId == nil || *via.RunnerId != w.runnerID {
		t.Fatalf("whoami via: %+v", via)
	}
	sess := me.JSON200.Session
	if sess == nil || sess.Scope != client.MeSessionScopeThread || sess.SessionId != s.Id || sess.ThreadId == nil || *sess.ThreadId != msg.ThreadId ||
		sess.TriggerActorIds == nil || len(*sess.TriggerActorIds) != 1 || (*sess.TriggerActorIds)[0] != w.carolMe.User.Id {
		t.Fatalf("whoami session: %+v", sess)
	}
	if strings.Contains(string(me.Body), m.JSON201.Token) {
		t.Fatalf("whoami shows the token")
	}

	// What it writes carries the token's via, not the headers'.
	written := reply(t, spoof, msg.ThreadId, "on it")
	v := written.Via
	if v == nil || v.Harness == nil || *v.Harness != "pi" || v.Label == nil || *v.Label != label || v.Repo == nil || *v.Repo != repo ||
		v.SessionId == nil || *v.SessionId != s.Id || v.Mode == nil || *v.Mode != client.WakeModeTalk {
		t.Fatalf("via of the reply: %+v", v)
	}
	// A header that would be refused for any other token (an unreported repo) isn't even looked at.
	if resp, _ := spoof.GetMeWithResponse(context.Background(), &client.GetMeParams{}, func(_ context.Context, req *http.Request) error {
		req.Header.Set("Hub-Repo", "github.com/evil/not-reported")
		return nil
	}); resp.JSON200 == nil {
		t.Fatalf("a session token with a Hub-Repo header: %d %s", resp.StatusCode(), resp.Body)
	}

	// Regression: a plain agent token keeps the headers it declares, and has no session.
	plain := api(t, w.base, client.Credentials{Token: agentToken(t, w.base, w.carolTokenPerson), Harness: "claude-code", Label: "#276 via"})
	pm, _ := plain.GetMeWithResponse(context.Background(), &client.GetMeParams{})
	if pm.JSON200 == nil || pm.JSON200.Session != nil || pm.JSON200.Via == nil || pm.JSON200.Via.Harness == nil || *pm.JSON200.Via.Harness != "claude-code" ||
		pm.JSON200.Via.Label == nil || *pm.JSON200.Via.Label != "#276 via" || pm.JSON200.Via.SessionId != nil {
		t.Fatalf("plain agent token: %d %s", pm.StatusCode(), pm.Body)
	}
}
