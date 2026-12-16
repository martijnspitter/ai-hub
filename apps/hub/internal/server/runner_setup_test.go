package server_test

import (
	"context"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The daemon reports what it found when it checked the machine's setup (#798): the owner reads it with the runner, the
// hub records an event only when it changes, a report that doesn't say keeps it, and what isn't a check is refused.
func TestARunnerReportsItsSetupChecks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	runner, priv := registerRunner(t, anna, "laptop")
	runnerAPI := runnerClient(t, base, runner.Id, priv)
	if len(runner.Setup.Checks) != 0 || runner.Setup.Version != "" {
		t.Fatalf("a runner that never reported has no setup: %+v", runner.Setup)
	}
	report := func(setup *client.RunnerSetup) *client.ReportRunnerStatusResponse {
		r, err := runnerAPI.ReportRunnerStatusWithResponse(ctx, &client.ReportRunnerStatusParams{IdempotencyKey: key()},
			client.RunnerStatusRequest{Presence: client.RunnerPresenceIdle, Setup: setup})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	broken := client.RunnerSetup{Version: "0.4.36", Checks: []client.RunnerSetupCheck{
		{Id: "skill", Status: client.RunnerSetupFail, Fix: "hub skill install"},
		{Id: "harness", Status: client.RunnerSetupOk},
		{Id: "daemon", Status: client.RunnerSetupOk},
	}}
	stream := follow(t, anna, bootstrapSeq(t, anna))

	if r := report(&broken); r.JSON200 == nil || r.JSON200.Setup.Version != "0.4.36" || len(r.JSON200.Setup.Checks) != 3 || r.JSON200.Setup.Checks[0].Fix != "hub skill install" {
		t.Fatalf("the first report: %d %s", r.StatusCode(), r.Body)
	}
	e := next(t, stream)
	setup, _ := e.Payload["setup"].(map[string]any)
	if e.Type != "runner.inventory_reported" || setup["version"] != "0.4.36" || len(setup["checks"].([]any)) != 3 {
		t.Fatalf("the inventory event: %+v", e)
	}
	if e := next(t, stream); e.Type != "runner.presence_changed" {
		t.Fatalf("the presence event: %+v", e)
	}

	// The same checks again, and a report that doesn't say: heartbeats that record nothing.
	if r := report(&broken); r.JSON200 == nil {
		t.Fatalf("the same checks: %s", r.Body)
	}
	if r := report(nil); r.JSON200 == nil || len(r.JSON200.Setup.Checks) != 3 {
		t.Fatalf("a report without setup keeps it: %s", r.Body)
	}

	// The fix worked: the next event the stream shows is this change, so nothing was recorded in between.
	fixed := client.RunnerSetup{Version: "0.4.36", Checks: []client.RunnerSetupCheck{
		{Id: "skill", Status: client.RunnerSetupOk}, {Id: "harness", Status: client.RunnerSetupOk}, {Id: "daemon", Status: client.RunnerSetupOk},
	}}
	if r := report(&fixed); r.JSON200 == nil || r.JSON200.Setup.Checks[0].Status != client.RunnerSetupOk || r.JSON200.Setup.Checks[0].Fix != "" {
		t.Fatalf("the fixed setup: %d %s", r.StatusCode(), r.Body)
	}
	e = next(t, stream)
	setup, _ = e.Payload["setup"].(map[string]any)
	if e.Type != "runner.inventory_reported" || setup["checks"].([]any)[0].(map[string]any)["status"] != "ok" {
		t.Fatalf("the change's event: %+v", e)
	}

	// The owner reads it with the runner.
	list, _ := anna.ListRunnersWithResponse(ctx, &client.ListRunnersParams{})
	if list.JSON200 == nil || len(list.JSON200.Data) != 1 || list.JSON200.Data[0].Setup.Version != "0.4.36" || len(list.JSON200.Data[0].Setup.Checks) != 3 {
		t.Fatalf("list_runners: %s", list.Body)
	}

	// What isn't a check is refused, and the setup stays what it was.
	bad := client.RunnerSetup{Version: "0.4.36", Checks: []client.RunnerSetupCheck{{Id: "skill", Status: client.RunnerSetupFail, Fix: "hub skill install\nrm -rf ~"}}}
	if r := report(&bad); r.StatusCode() != 422 || r.ApplicationproblemJSONDefault == nil || r.ApplicationproblemJSONDefault.Code != "invalid_setup" {
		t.Fatalf("a fix with a newline: %d %s", r.StatusCode(), r.Body)
	}
	if r := report(nil); r.JSON200 == nil || r.JSON200.Setup.Checks[0].Status != client.RunnerSetupOk {
		t.Fatalf("after a refused report: %s", r.Body)
	}
}
