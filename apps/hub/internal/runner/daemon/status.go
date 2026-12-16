package daemon

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The runner's status reports: its presence and inventory to the hub every StatusEvery and whenever turns start or
// end, with the owner's folders for its repos read before each (placements.go).

// RunnerInventory is what a runner reports it can run: harness names and repos as normalised remotes
// (NormalizeRemote), never local paths.
type RunnerInventory struct {
	Harnesses []string
	Repos     []string
}

// signalStatus tells the status reporter that something it reports changed.
func (d *Daemon) signalStatus() {
	select {
	case d.turnsChanged <- struct{}{}:
	default:
	}
}

// presence is the runner's presence now: working while a turn runs, else idle.
func (d *Daemon) presence() client.RunnerPresence {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.turns > 0 {
		return client.RunnerPresenceWorking
	}
	return client.RunnerPresenceIdle
}

// reportStatus reports the runner's presence and inventory every StatusEvery and whenever turns start or end, until
// ctx is cancelled; then it reports offline. Run reports the first time.
func (d *Daemon) reportStatus(ctx context.Context) {
	tick := time.NewTicker(d.cfg.StatusEvery)
	defer tick.Stop()
	setupDone := make(chan struct{})
	go func() {
		defer close(setupDone)
		d.guard("check setup", func() { d.watchSetup(ctx) })
	}()
	defer func() { <-setupDone }()
	for {
		select {
		case <-ctx.Done():
			stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			d.report(stopCtx, client.RunnerPresenceOffline)
			return
		case <-tick.C:
		case <-d.turnsChanged:
		}
		d.report(ctx, d.presence())
	}
}

func (d *Daemon) report(ctx context.Context, presence client.RunnerPresence) {
	var checks []placementCheck
	if presence != client.RunnerPresenceOffline {
		checks = d.syncPlacements(ctx) // the owner's folders first: the inventory below names the repos they are checkouts of
	}
	harnesses, repos := append([]string{}, d.cfg.Runner.Harnesses...), d.inventoryRepos()
	canServe, managed := d.canServe(), d.managedBytes()
	var views *[]string
	if presence != client.RunnerPresenceOffline {
		views = d.detectViewers(ctx) // Rex installed or removed meanwhile is picked up here (#706)
	}
	resp, err := d.cfg.API.ReportRunnerStatusWithResponse(ctx, &client.ReportRunnerStatusParams{IdempotencyKey: "status-" + uuid.NewString()},
		client.RunnerStatusRequest{Presence: presence, Harnesses: &harnesses, Repos: &repos, CanServe: &canServe, ManagedClonesBytes: &managed, Isolation: d.isolationReport(), KeepingAwake: ptr(d.keepingAwake()), CanOpenViews: views, Setup: d.setupReport(presence)})
	if err == nil && resp.JSON200 == nil {
		err = problemError("report_runner_status", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
	}
	if err == nil && presence != client.RunnerPresenceOffline {
		d.setKeepAwake(resp.JSON200.KeepAwake) // the owner's setting, read on start and followed with every report
		d.reportChecks(ctx, checks)
	}
	if err != nil && ctx.Err() == nil {
		d.log.WarnContext(ctx, "couldn't report the runner's status", "presence", presence, "error", err)
	}
}

// isolationReport is the isolation the runner reports with its inventory.
func (d *Daemon) isolationReport() *client.RunnerIsolation {
	name := d.cfg.Isolation
	if name == "" {
		name = IsolationNone
	}
	version := d.cfg.IsolationVersion
	return &client.RunnerIsolation{Name: client.RunnerIsolationName(name), Version: &version}
}
