package app_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/app"
	messaging "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/messaging/store"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
)

// failingNoticeLimits lets the loop guard refuse (a budget of 0 agent messages) and fails the notice's own read of
// the limits, so the second Execute of a refusal fails.
type failingNoticeLimits struct{ calls atomic.Int32 }

func (l *failingNoticeLimits) AgentLimits(context.Context, pgx.Tx, string) (int, int, error) {
	if l.calls.Add(1) > 1 {
		return 0, 0, errors.New("limits unavailable")
	}
	return 100, 0, nil
}

func TestALoopGuardNoticeThatFailsIsLogged(t *testing.T) {
	ctx := context.Background()
	pool, err := db.Open(ctx, testpg.Database(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	events := eventstore.New(pool, eventstore.Options{Projectors: store.Projectors()})
	svc := messaging.New(events, pool, people, admins{}, nil,
		messaging.WithLimits(&failingNoticeLimits{}), messaging.WithLogger(slog.New(slog.NewTextHandler(&logs, nil))))

	if _, err := svc.CreateChannel(ctx, actor("anna"), "k1", "dev", "", ""); err != nil {
		t.Fatal(err)
	}
	root, err := svc.Post(ctx, actor("anna"), "k2", "dev", "hello", nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.Reply(ctx, actor("bob/agent"), "k3", root.Message.ID, "secret-content-xyz", nil, root.Message.ID, "")
	if err == nil || !strings.Contains(err.Error(), "agent") {
		t.Fatalf("the loop guard refuses the reply: %v", err)
	}
	out := logs.String()
	if !strings.Contains(out, "loop guard notice not posted") || !strings.Contains(out, root.Message.ThreadID) || !strings.Contains(out, "agt_bob") {
		t.Fatalf("the failed notice is logged with its thread and actor: %q", out)
	}
	if strings.Contains(out, "secret-content-xyz") {
		t.Fatal("the log carries no message content")
	}
}

// A mention resolves through the command's transaction: it sees a person that transaction created.
func TestMentionsResolveInTheTransaction(t *testing.T) {
	ctx := context.Background()
	pool, err := db.Open(ctx, testpg.Database(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatal(err)
	}
	events := eventstore.New(pool, eventstore.Options{Projectors: store.Projectors()})
	svc := messaging.New(events, pool, people, admins{}, nil, messaging.WithTxHandles(app.TxActors{}))

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `INSERT INTO users (id, handle, email, display_name, avatar_url, role, created_at)
		VALUES ('usr_dina', 'dina', 'dina@acme.test', 'Dina', '', 'member', now())`); err != nil {
		t.Fatal(err)
	}
	got, err := svc.MentionsTx(ctx, tx, "ping @dina")
	if err != nil || len(got) != 1 || got[0] != "usr_dina" {
		t.Fatalf("MentionsTx = %v, %v; want [usr_dina]", got, err)
	}
}
