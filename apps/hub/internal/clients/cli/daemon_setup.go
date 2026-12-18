package cli

import (
	"context"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/setupcheck"
)

// daemonSetupChecks is what the daemon reports of this machine's setup (#798): the checks of `hub doctor` that need no hub
// (the hub skill, the harness it runs, its own service), computed in the daemon's own environment and for the harness it
// actually runs (the flags may differ from what daemon.env says). The daemon sends the ids, statuses and fixes only.
func daemonSetupChecks(opts *options, recipe daemon.Recipe) func(ctx context.Context) []setupcheck.Result {
	return func(ctx context.Context) []setupcheck.Result {
		use := setupcheck.Harness{Name: recipe.Harness, Bin: recipe.Bin}
		return []setupcheck.Result{skillCheck(opts), harnessCheckOf(ctx, opts, use, recipe), daemonCheck(ctx, opts)}
	}
}
