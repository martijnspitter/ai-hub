package app_test

import (
	"context"
	"io"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
)

// directory stands in for the identity module behind the auth.Directory port.
type directory map[string]auth.Profile // by handle

func (d directory) Profiles(_ context.Context, ids []string) (map[string]auth.Profile, error) {
	out := map[string]auth.Profile{}
	for _, p := range d {
		if slices.Contains(ids, p.ID) {
			out[p.ID] = p
		}
	}
	return out, nil
}

func (d directory) ProfilesByHandle(_ context.Context, handles []string) (map[string]auth.Profile, error) {
	out := map[string]auth.Profile{}
	for _, h := range handles {
		if p, ok := d[h]; ok {
			out[h] = p
		}
	}
	return out, nil
}

func (d directory) Unit(_ context.Context, id string) ([]string, error) {
	for h, p := range d {
		if p.ID != id {
			continue
		}
		if owner, ok := strings.CutSuffix(h, "/agent"); ok {
			return []string{d[owner].ID, id}, nil
		}
		return []string{id, d[h+"/agent"].ID}, nil
	}
	return []string{id}, nil
}

// admins stands in for the identity module behind the Admins port: these people are admins.
type admins map[string]bool

func (a admins) IsAdmin(_ context.Context, actor auth.Actor) (bool, error) {
	return actor.Credential == auth.CredentialPerson && a[actor.ID], nil
}

var people = directory{
	"anna": anna, "anna/agent": agentOf("agt_anna", "anna/agent", "Anna's agent", anna),
	"bob": bob, "bob/agent": agentOf("agt_bob", "bob/agent", "Bob's agent", bob),
	"carol": carol, "carol/agent": agentOf("agt_carol", "carol/agent", "Carol's agent", carol),
}

var (
	anna  = auth.Profile{Kind: "user", ID: "usr_anna", Handle: "anna", DisplayName: "Anna"}
	bob   = auth.Profile{Kind: "user", ID: "usr_bob", Handle: "bob", DisplayName: "Bob"}
	carol = auth.Profile{Kind: "user", ID: "usr_carol", Handle: "carol", DisplayName: "Carol"}
)

// agentOf is a personal agent: it acts on behalf of its owner (ADR-0027).
func agentOf(id, handle, name string, owner auth.Profile) auth.Profile {
	return auth.Profile{Kind: "agent", ID: id, Handle: handle, DisplayName: name, OnBehalfOf: &owner}
}

func actor(handle string) auth.Actor {
	p := people[handle]
	return auth.Actor{Kind: auth.Kind(p.Kind), ID: p.ID}
}

func setup(t *testing.T) (*app.Service, *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	pool, err := db.Open(ctx, testpg.Database(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool, slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
		t.Fatal(err)
	}
	events := eventstore.New(pool, eventstore.Options{Projectors: store.Projectors()})
	return app.New(events, pool, people, admins{"usr_carol": true}, nil), pool
}

func TestCanSeeScopeFollowsTheParticipantsUnits(t *testing.T) {
	ctx := context.Background()
	svc, pool := setup(t)
	ch, err := svc.CreateChannel(ctx, actor("anna"), "k1", "dev", "", "")
	if err != nil {
		t.Fatal(err)
	}
	dm, created, err := svc.StartDirect(ctx, actor("anna/agent"), "k2", []string{"bob"})
	if err != nil || !created {
		t.Fatalf("start direct: %v %v", created, err)
	}
	if _, err := svc.PostDirect(ctx, actor("anna/agent"), "k3", dm.Space.ID, "Can you review?", nil, "", "", nil); err != nil {
		t.Fatal(err)
	}

	// Events of a direct conversation carry its scope, so the stream can filter them.
	var scope string
	if err := pool.QueryRow(ctx, "SELECT scope FROM events WHERE type = 'message.posted' ORDER BY seq DESC LIMIT 1").Scan(&scope); err != nil ||
		scope != "space:"+dm.Space.ID {
		t.Fatalf("message.posted scope = %q, %v; want space:%s", scope, err, dm.Space.ID)
	}

	for _, tc := range []struct {
		who, scope string
		want       bool
	}{
		{"carol", "org", true},
		{"carol", "space:" + ch.Space.ID, true},
		{"anna", "space:" + dm.Space.ID, true}, // through her agent
		{"bob", "space:" + dm.Space.ID, true},
		{"bob/agent", "space:" + dm.Space.ID, true}, // through Bob
		{"carol", "space:" + dm.Space.ID, false},
		{"carol/agent", "space:" + dm.Space.ID, false},
		{"anna", "space:spc_unknown", false},
		{"anna", "thread:" + dm.Space.ID, false},
	} {
		got, err := svc.CanSeeScope(ctx, actor(tc.who), tc.scope)
		if err != nil || got != tc.want {
			t.Errorf("%s CanSeeScope(%s) = %v, %v; want %v", tc.who, tc.scope, got, err, tc.want)
		}
	}

	// A mention pulls Carol in; from then on she sees the conversation's events.
	if _, err := svc.PostDirect(ctx, actor("bob"), "k4", dm.Space.ID, "@carol/agent can you help?", nil, "", "", nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := svc.CanSeeScope(ctx, actor("carol"), "space:"+dm.Space.ID); !got {
		t.Fatal("carol's agent was mentioned, so carol's unit sees the conversation")
	}
}
