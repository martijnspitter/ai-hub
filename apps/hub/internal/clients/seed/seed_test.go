package seed_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/seed"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func startHub(t *testing.T, dev bool) string {
	t.Helper()
	cfg := config.Defaults()
	cfg.Dev = dev
	cfg.Database.URL = testpg.Database(t)
	ctx, cancel := context.WithCancel(context.Background())
	s, err := server.New(ctx, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- s.Serve(ctx, ln) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
		s.Close()
	})
	return "http://" + ln.Addr().String()
}

// snapshot is what a person sees of the seeded hub, to compare two runs.
type snapshot struct {
	channels, threads, tasks, swarms, subAgents, runners int
	presence                                             client.RunnerPresence
}

func take(t *testing.T, base, email string) (snapshot, *client.ClientWithResponses) {
	t.Helper()
	ctx := context.Background()
	anon, _ := client.NewClientWithResponses(base + "/v1")
	tok, err := anon.CreateDevTokenWithResponse(ctx, client.DevTokenRequest{Email: openapi_types.Email(email)})
	if err != nil || tok.JSON201 == nil {
		t.Fatalf("sign in: %v", err)
	}
	c, _ := client.NewClientWithResponses(base+"/v1", client.WithCredentials(client.Credentials{Token: tok.JSON201.Token}))
	var s snapshot
	ch, err := c.ListChannelsWithResponse(ctx, &client.ListChannelsParams{})
	if err != nil || ch.JSON200 == nil {
		t.Fatalf("list_channels: %v", err)
	}
	s.channels = len(ch.JSON200.Data)
	for _, c2 := range ch.JSON200.Data {
		th, err := c.ListThreadsWithResponse(ctx, c2.Id, &client.ListThreadsParams{})
		if err != nil || th.JSON200 == nil {
			t.Fatalf("list_threads: %v", err)
		}
		s.threads += len(th.JSON200.Data)
	}
	tasks, err := c.ListTasksWithResponse(ctx, &client.ListTasksParams{})
	if err != nil || tasks.JSON200 == nil {
		t.Fatalf("list_tasks: %v", err)
	}
	s.tasks = len(tasks.JSON200.Data)
	sw, err := c.ListSwarmsWithResponse(ctx, &client.ListSwarmsParams{})
	if err != nil || sw.JSON200 == nil {
		t.Fatalf("list_swarms: %v", err)
	}
	s.swarms = len(sw.JSON200.Data)
	for _, w := range sw.JSON200.Data {
		s.subAgents += len(w.SubAgents)
	}
	rn, err := c.ListRunnersWithResponse(ctx, &client.ListRunnersParams{})
	if err != nil || rn.JSON200 == nil {
		t.Fatalf("list_runners: %v", err)
	}
	s.runners = len(rn.JSON200.Data)
	for _, r := range rn.JSON200.Data {
		s.presence = r.Presence
	}
	return s, c
}

func TestSeedFillsADevHubAndRunsTwice(t *testing.T) {
	base := startHub(t, true)
	ctx := context.Background()

	res, err := seed.Run(ctx, seed.Config{Server: base})
	if err != nil {
		t.Fatal(err)
	}
	res.Close()
	anna1, c := take(t, base, "anna@acme.test")
	bob1, _ := take(t, base, "bob@acme.test")

	if anna1.channels < 3 || anna1.threads < 10 || anna1.tasks < 4 || anna1.swarms != 1 || anna1.subAgents != 3 {
		t.Fatalf("the seeded hub is thin: %+v", anna1)
	}
	if anna1.runners != 1 || bob1.runners != 1 {
		t.Fatalf("one runner each: %d, %d", anna1.runners, bob1.runners)
	}
	// An idle and a working agent, through their runners.
	if anna1.presence != client.RunnerPresenceWorking || bob1.presence != client.RunnerPresenceIdle {
		t.Fatalf("presence: %v %v", anna1.presence, bob1.presence)
	}
	// Anna has an ask to answer (Bob's agent's) and an answered one.
	asks, err := c.ListAsksWithResponse(ctx, &client.ListAsksParams{})
	if err != nil || asks.JSON200 == nil || len(asks.JSON200.Data) < 2 {
		t.Fatalf("list_asks: %v %s", err, asks.Body)
	}

	// A second run adds nothing: same channels, threads, tasks, one swarm, one runner each.
	res, err = seed.Run(ctx, seed.Config{Server: base})
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	res.Close()
	anna2, _ := take(t, base, "anna@acme.test")
	bob2, _ := take(t, base, "bob@acme.test")
	if anna1 != anna2 || bob1 != bob2 {
		t.Fatalf("the second run changed the hub:\n first  %+v %+v\n second %+v %+v", anna1, bob1, anna2, bob2)
	}
}

func TestSeedHoldKeepsPresenceAndStops(t *testing.T) {
	base := startHub(t, true)
	res, err := seed.Run(context.Background(), seed.Config{Server: base})
	if err != nil {
		t.Fatal(err)
	}
	defer res.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := res.Hold(ctx); err != nil {
		t.Fatalf("hold stops without error when its context ends: %v", err)
	}
}

func TestSeedRefusesAHubThatIsNotInDevMode(t *testing.T) {
	_, err := seed.Run(context.Background(), seed.Config{Server: startHub(t, false)})
	if err == nil {
		t.Fatal("seeded a hub that is not in dev mode")
	}
}
