package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The token ledger (#334): every mint and every revocation of a person, agent, runner or session token leaves a
// token.issued or token.revoked event, with ids and never the token or its hash (ADR-0012).

type tokenEvent struct {
	Type    string
	Actor   string
	Payload map[string]any
}

func (e tokenEvent) str(k string) string { s, _ := e.Payload[k].(string); return s }

// tokenEventsOf are the ledger events about a token, oldest first.
func tokenEventsOf(t *testing.T, pool *pgxpool.Pool, tokenID string) []tokenEvent {
	t.Helper()
	rows, err := pool.Query(context.Background(), `SELECT type, actor_id, payload FROM events
		WHERE type IN ('token.issued', 'token.revoked') AND payload->>'token_id' = $1 ORDER BY seq`, tokenID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []tokenEvent
	for rows.Next() {
		var e tokenEvent
		var raw []byte
		if err := rows.Scan(&e.Type, &e.Actor, &raw); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &e.Payload); err != nil {
			t.Fatal(err)
		}
		out = append(out, e)
	}
	return out
}

func wantEvents(t *testing.T, pool *pgxpool.Pool, tokenID string, types ...string) []tokenEvent {
	t.Helper()
	got := tokenEventsOf(t, pool, tokenID)
	var have []string
	for _, e := range got {
		have = append(have, e.Type)
	}
	if strings.Join(have, ",") != strings.Join(types, ",") {
		t.Fatalf("token %s events: %v, want %v", tokenID, have, types)
	}
	return got
}

func TestEveryTokenMintAndRevokeLeavesAnEvent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newMintWorld(t)
	pool := openPool(t, w.databaseURL)
	annaID := w.annaMe.User.Id

	listed, _ := w.anna.ListTokensWithResponse(ctx, &client.ListTokensParams{})
	if listed.JSON200 == nil {
		t.Fatalf("list_tokens: %s", listed.Body)
	}
	var personID, agentID string
	for _, tk := range listed.JSON200.Data {
		switch {
		case tk.Name == "test agent":
			agentID = tk.Id
		case tk.Kind == "person":
			personID = tk.Id
		}
	}

	t.Run("a person token and an agent token", func(t *testing.T) {
		p := wantEvents(t, pool, personID, "token.issued")[0]
		if p.str("kind") != "person" || p.str("user_id") != annaID || p.Actor != annaID || p.str("expires_at") == "" || p.str("agent_id") != "" {
			t.Errorf("person token.issued: %+v", p)
		}
		a := wantEvents(t, pool, agentID, "token.issued")[0]
		if a.str("kind") != "agent" || a.str("user_id") != annaID || a.str("agent_id") == "" || a.str("name") != "test agent" {
			t.Errorf("agent token.issued: %+v", a)
		}
	})

	t.Run("a runner token", func(t *testing.T) {
		r := exchange(t, w.base, assertion(t, w.key, w.runnerID, instanceID(t, w.base), time.Now()))
		if r.JSON201 == nil {
			t.Fatalf("create_runner_token: %s", r.Body)
		}
		e := wantEvents(t, pool, r.JSON201.Id, "token.issued")[0]
		if e.str("kind") != "runner" || e.str("runner_id") != w.runnerID || e.str("user_id") != annaID || e.str("agent_id") == "" {
			t.Errorf("runner token.issued: %+v", e)
		}
	})

	t.Run("a session token, replaced by a new mint, then ended with its turn", func(t *testing.T) {
		msg := post(t, w.carol, "dev", "@anna/agent a question "+key())
		s := w.mustStart(t, msg.ThreadId, nil)
		_, first := w.mustMint(t, s.Id)
		e := wantEvents(t, pool, first.Id, "token.issued")[0]
		if e.str("kind") != "session" || e.str("session_id") != s.Id || e.str("scope") != "thread" || e.str("mode") == "" || e.str("runner_id") != w.runnerID {
			t.Errorf("session token.issued: %+v", e)
		}
		_, second := w.mustMint(t, s.Id)
		wantEvents(t, pool, second.Id, "token.issued")
		if r := wantEvents(t, pool, first.Id, "token.issued", "token.revoked")[1]; r.str("reason") != "replaced" || r.str("kind") != "session" || r.str("session_id") != s.Id {
			t.Errorf("replaced token.revoked: %+v", r)
		}
		if r, _ := w.runner.RevokeSessionTokenWithResponse(ctx, second.Id); r.StatusCode() != http.StatusNoContent {
			t.Fatalf("revoke_session_token: %d %s", r.StatusCode(), r.Body)
		}
		if r := wantEvents(t, pool, second.Id, "token.issued", "token.revoked")[1]; r.str("reason") != "turn_ended" {
			t.Errorf("turn_ended token.revoked: %+v", r)
		}
		// Revoking again changes nothing and writes nothing.
		if r, _ := w.runner.RevokeSessionTokenWithResponse(ctx, second.Id); r.StatusCode() != http.StatusNoContent {
			t.Fatalf("revoke_session_token again: %d %s", r.StatusCode(), r.Body)
		}
		wantEvents(t, pool, second.Id, "token.issued", "token.revoked")
	})

	t.Run("the owner revokes a token by id", func(t *testing.T) {
		if r, _ := w.anna.RevokeTokenWithResponse(ctx, agentID); r.StatusCode() != http.StatusNoContent {
			t.Fatalf("revoke_token: %d %s", r.StatusCode(), r.Body)
		}
		e := wantEvents(t, pool, agentID, "token.issued", "token.revoked")[1]
		if e.str("reason") != "owner" || e.str("kind") != "agent" || e.Actor != annaID {
			t.Errorf("token.revoked: %+v", e)
		}
		if r, _ := w.anna.RevokeTokenWithResponse(ctx, agentID); r.StatusCode() != http.StatusNoContent {
			t.Fatalf("revoke_token again: %d", r.StatusCode())
		}
		wantEvents(t, pool, agentID, "token.issued", "token.revoked") // a revoked token revoked again: no second event
	})

	t.Run("a token signs itself out, and so does a web session", func(t *testing.T) {
		bobToken := devToken(t, w.base, "dora@acme.test", "Dora")
		dora := api(t, w.base, client.Credentials{Token: bobToken})
		l, _ := dora.ListTokensWithResponse(ctx, &client.ListTokensParams{})
		if l.JSON200 == nil || len(l.JSON200.Data) == 0 {
			t.Fatalf("list_tokens: %s", l.Body)
		}
		id := l.JSON200.Data[0].Id
		if r, _ := dora.RevokeCurrentTokenWithResponse(ctx); r.StatusCode() != http.StatusNoContent {
			t.Fatalf("revoke_current_token: %d %s", r.StatusCode(), r.Body)
		}
		if e := wantEvents(t, pool, id, "token.issued", "token.revoked")[1]; e.str("reason") != "sign_out" {
			t.Errorf("token.revoked: %+v", e)
		}

		web := newBrowser(t, w.base)
		web.devLogin(t, "erin@acme.test", "Erin")
		var before int
		count := `SELECT count(*) FROM events WHERE type = 'token.revoked' AND payload->>'reason' = 'sign_out'`
		if err := pool.QueryRow(ctx, count).Scan(&before); err != nil {
			t.Fatal(err)
		}
		if out, _ := web.api(t, true).DeleteSessionWithResponse(ctx, &client.DeleteSessionParams{}); out.StatusCode() != http.StatusNoContent {
			t.Fatalf("delete_session: %d %s", out.StatusCode(), out.Body)
		}
		var after int
		if err := pool.QueryRow(ctx, count).Scan(&after); err != nil || after != before+1 {
			t.Fatalf("a web sign-out writes one token.revoked: %d -> %d %v", before, after, err)
		}
	})

	t.Run("no event carries a token, a hash or a secret", func(t *testing.T) {
		rows, err := pool.Query(ctx, `SELECT payload::text FROM events WHERE type IN ('token.issued', 'token.revoked')`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		hashes, err := pool.Query(ctx, `SELECT token_hash FROM api_tokens`)
		if err != nil {
			t.Fatal(err)
		}
		var stored []string
		for hashes.Next() {
			var h string
			_ = hashes.Scan(&h)
			stored = append(stored, h)
		}
		hashes.Close()
		n := 0
		for rows.Next() {
			var p string
			_ = rows.Scan(&p)
			n++
			if strings.Contains(p, "hubt_") || strings.Contains(p, "hash") {
				t.Errorf("a token event looks like it holds a secret: %s", p)
			}
			for _, h := range stored {
				if strings.Contains(p, h) {
					t.Errorf("a token event carries a token hash: %s", p)
				}
			}
		}
		if n < 8 {
			t.Errorf("expected the ledger to have events, got %d", n)
		}
	})
}
