package server

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
)

// A late dependency that is never bound fails New with its name, instead of a nil at runtime.
func TestNewFailsOnAnUnboundLateDependency(t *testing.T) {
	t.Parallel()
	cfg := config.Defaults()
	cfg.Dev = true
	cfg.Database.URL = testpg.Database(t)
	cfg.DataDir = t.TempDir()
	for _, name := range []string{"sessions", "inbox", "asks"} {
		_, err := New(context.Background(), cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), func(o *options) { o.skipBind = []string{name} })
		if err == nil || !strings.Contains(err.Error(), "never bound: "+name) {
			t.Errorf("skipping %s: err = %v, want it to name the unbound dependency", name, err)
		}
	}
}

func TestBinderCheckListsEveryUnboundName(t *testing.T) {
	t.Parallel()
	b := &binder{}
	a := newLate[int](b, "a")
	newLate[int](b, "b")
	newLate[int](b, "c")
	a.Bind(1)
	if err := b.check(); err == nil || !strings.Contains(err.Error(), "b, c") {
		t.Fatalf("check = %v, want b, c unbound", err)
	}
}
