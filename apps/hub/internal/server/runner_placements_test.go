package server_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

const placementFolder = "/Users/anna/src/acme/web-app"

func listPlacements(t *testing.T, c *client.ClientWithResponses, runnerID string) *client.ListRunnerRepoPlacementsResponse {
	t.Helper()
	r, err := c.ListRunnerRepoPlacementsWithResponse(context.Background(), runnerID, &client.ListRunnerRepoPlacementsParams{})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func setPlacement(t *testing.T, c *client.ClientWithResponses, runnerID, repoID string, mode client.RepoPlacementMode, folder string) *client.SetRunnerRepoPlacementResponse {
	t.Helper()
	body := client.SetRunnerRepoPlacementRequest{Mode: mode}
	if folder != "" {
		body.Folder = &folder
	}
	r, err := c.SetRunnerRepoPlacementWithResponse(context.Background(), runnerID, repoID, &client.SetRunnerRepoPlacementParams{IdempotencyKey: key()}, body)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func reportPlacement(t *testing.T, c *client.ClientWithResponses, repoID string, check client.RepoPlacementCheck) *client.ReportRunnerRepoPlacementsResponse {
	t.Helper()
	r, err := c.ReportRunnerRepoPlacementsWithResponse(context.Background(), &client.ReportRunnerRepoPlacementsParams{IdempotencyKey: key()},
		client.ReportRunnerRepoPlacementsRequest{Checks: []struct {
			Check  client.RepoPlacementCheck `json:"check"`
			RepoId string                    `json:"repo_id"`
		}{{Check: check, RepoId: repoID}}})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// storedFolders are the folders the event log holds for placement events, in order ("" for a redacted or an automatic one).
func storedFolders(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	rows, err := pool.Query(context.Background(), `SELECT payload->>'folder' FROM events WHERE type = 'runner.repo_placement_set' ORDER BY seq`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var f string
		if err := rows.Scan(&f); err != nil {
			t.Fatal(err)
		}
		out = append(out, f)
	}
	return out
}

func placementRows(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM runner_repo_placements`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// seen reads a stream until the message the viewer's own client posted arrives, and returns every event before it.
func seenUntil(t *testing.T, ch <-chan client.Event, messageBody string) []client.Event {
	t.Helper()
	var out []client.Event
	deadline := time.After(10 * time.Second)
	for {
		select {
		case e := <-ch:
			out = append(out, e)
			if b, _ := e.Payload["body"].(string); e.Type == "message.posted" && b == messageBody {
				return out
			}
		case <-deadline:
			t.Fatalf("never saw the message %q; saw %d events", messageBody, len(out))
		}
	}
}

// A runner's folder for a repo is kept on the hub (#603, ADR-0013 amendment 2): its owner sets and reads it, its daemon
// reads it with its runner token, and nobody else ever sees a path: not another person, not any agent, not the stream.
func TestARunnersFolderIsReadByItsOwnerAndItsDaemonOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	pool := openPool(t, databaseURL)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	repos := addOrgRepos(t, anna, "github.com/acme/web-app", "github.com/acme/api")
	web, api := repos[0].Id, repos[1].Id
	runner, priv := registerRunner(t, anna, "laptop")
	runnerAPI := runnerClient(t, base, runner.Id, priv)
	createChannel(t, anna, "dev")
	for _, c := range []*client.ClientWithResponses{bob} {
		if r, _ := c.JoinChannelWithResponse(ctx, "dev", &client.JoinChannelParams{IdempotencyKey: key()}); r.JSON200 == nil {
			t.Fatalf("join_channel: %s", r.Body)
		}
	}
	bobStream, agentStream, annaStream := follow(t, bob, bootstrapSeq(t, bob)), follow(t, annasAgent, bootstrapSeq(t, annasAgent)), follow(t, anna, bootstrapSeq(t, anna))

	// Every repo on the list is automatic until the owner chooses.
	if r := listPlacements(t, anna, runner.Id); r.JSON200 == nil || len(r.JSON200.Data) != 2 || r.JSON200.Data[0].Mode != client.RepoPlacementAutomatic ||
		r.JSON200.Data[0].Folder != nil || r.JSON200.Data[0].Check != nil || r.JSON200.Data[0].Repo != "github.com/acme/web-app" {
		t.Fatalf("list_runner_repo_placements: %d %s", r.StatusCode(), r.Body)
	}

	if r := setPlacement(t, anna, runner.Id, web, client.RepoPlacementFolder, placementFolder); r.JSON200 == nil || r.JSON200.Folder == nil || *r.JSON200.Folder != placementFolder ||
		r.JSON200.Mode != client.RepoPlacementFolder || r.JSON200.Check != nil {
		t.Fatalf("set_runner_repo_placement: %d %s", r.StatusCode(), r.Body)
	}
	if e := next(t, annaStream); e.Type != "runner.repo_placement_set" || e.Payload["folder"] != placementFolder || e.Payload["repo_id"] != web {
		t.Fatalf("the owner's stream: %+v", e)
	}

	// The daemon reads its own placements, with the folder; the owner too.
	for name, c := range map[string]*client.ClientWithResponses{"runner": runnerAPI, "owner": anna} {
		if r := listPlacements(t, c, runner.Id); r.JSON200 == nil || r.JSON200.Data[0].Folder == nil || *r.JSON200.Data[0].Folder != placementFolder {
			t.Errorf("%s reads the folder: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	// Nobody else: another person doesn't find the runner, and every agent token is refused, the owner's own agent
	// included; none of them can set one.
	if r := listPlacements(t, bob, runner.Id); r.StatusCode() != 404 || strings.Contains(string(r.Body), "Users") {
		t.Errorf("another person reads it: %d %s", r.StatusCode(), r.Body)
	}
	for name, c := range map[string]*client.ClientWithResponses{"anna's agent": annasAgent, "bob's agent": bobsAgent} {
		if r := listPlacements(t, c, runner.Id); r.StatusCode() != 403 || !strings.Contains(string(r.Body), "placements_owner_and_runner_only") || strings.Contains(string(r.Body), "Users") {
			t.Errorf("%s reads it: %d %s", name, r.StatusCode(), r.Body)
		}
		if r := setPlacement(t, c, runner.Id, web, client.RepoPlacementAutomatic, ""); r.StatusCode() != 403 || !strings.Contains(string(r.Body), "person_only") {
			t.Errorf("%s sets it: %d %s", name, r.StatusCode(), r.Body)
		}
	}
	if r := setPlacement(t, runnerAPI, runner.Id, web, client.RepoPlacementAutomatic, ""); r.StatusCode() != 403 || !strings.Contains(string(r.Body), "person_only") {
		t.Errorf("the runner sets its own: %d %s", r.StatusCode(), r.Body)
	}
	if r := setPlacement(t, bob, runner.Id, web, client.RepoPlacementFolder, "/Users/bob/web-app"); r.StatusCode() != 404 {
		t.Errorf("another person sets it: %d %s", r.StatusCode(), r.Body)
	}
	other, otherKey := registerRunner(t, bob, "bob's laptop")
	if r := listPlacements(t, runnerAPI, other.Id); r.StatusCode() != 403 {
		t.Errorf("a runner reads another runner's: %d %s", r.StatusCode(), r.Body)
	}
	_ = otherKey

	// Refusals.
	for folder, code := range map[string]string{"relative/path": "invalid_folder", "/a\x1b[2J": "invalid_folder"} {
		if r := setPlacement(t, anna, runner.Id, web, client.RepoPlacementFolder, folder); r.StatusCode() != 422 || !strings.Contains(string(r.Body), code) {
			t.Errorf("folder %q: %d %s", folder, r.StatusCode(), r.Body)
		}
	}
	if r := setPlacement(t, anna, runner.Id, "repo_01jd7k6n9fexbr5q2w8y3zt4hr", client.RepoPlacementAutomatic, ""); r.StatusCode() != 404 || !strings.Contains(string(r.Body), "repo_not_found") {
		t.Errorf("an unknown repo: %d %s", r.StatusCode(), r.Body)
	}
	if r := setPlacement(t, anna, runner.Id, api, client.RepoPlacementAutomatic, "/x"); r.StatusCode() != 422 {
		t.Errorf("automatic with a folder: %d %s", r.StatusCode(), r.Body)
	}

	// The daemon reports what it found; the owner sees it, never a path from the daemon.
	if r := reportPlacement(t, runnerAPI, web, client.RepoPlacementOk); r.StatusCode() != 204 {
		t.Fatalf("report_runner_repo_placements: %d %s", r.StatusCode(), r.Body)
	}
	if r := reportPlacement(t, annasAgent, web, client.RepoPlacementOk); r.StatusCode() != 403 {
		t.Errorf("an agent token reports: %d %s", r.StatusCode(), r.Body)
	}
	if r := listPlacements(t, anna, runner.Id); r.JSON200 == nil || r.JSON200.Data[0].Check == nil || *r.JSON200.Data[0].Check != client.RepoPlacementOk || r.JSON200.Data[0].CheckedAt == nil {
		t.Fatalf("the owner reads the check: %s", r.Body)
	}
	// An automatic repo only knows about the environment; a stale report for it is ignored.
	reportPlacement(t, runnerAPI, api, client.RepoPlacementNotFound)
	if r := listPlacements(t, anna, runner.Id); r.JSON200 == nil || r.JSON200.Data[1].Check != nil {
		t.Fatalf("a stale check was recorded: %s", r.Body)
	}
	reportPlacement(t, runnerAPI, api, client.RepoPlacementSetByEnvironment)
	if r := listPlacements(t, anna, runner.Id); r.JSON200 == nil || r.JSON200.Data[1].Check == nil || *r.JSON200.Data[1].Check != client.RepoPlacementSetByEnvironment ||
		r.JSON200.Data[1].Mode != client.RepoPlacementAutomatic {
		t.Fatalf("set_by_environment: %s", r.Body)
	}

	// A different folder forgets the check, and the replaced folder leaves the log.
	if r := setPlacement(t, anna, runner.Id, web, client.RepoPlacementFolder, "/srv/web-app"); r.JSON200 == nil || r.JSON200.Check != nil {
		t.Fatalf("a new folder: %d %s", r.StatusCode(), r.Body)
	}
	if got := storedFolders(t, pool); len(got) != 2 || got[0] != "" || got[1] != "/srv/web-app" {
		t.Fatalf("the log's folders after a change: %q", got)
	}
	// Setting what is there records nothing.
	if r := setPlacement(t, anna, runner.Id, web, client.RepoPlacementFolder, "/srv/web-app"); r.JSON200 == nil || len(storedFolders(t, pool)) != 2 {
		t.Fatalf("the same again: %d %s", r.StatusCode(), r.Body)
	}
	// Clearing it removes the folder everywhere.
	if r := setPlacement(t, anna, runner.Id, web, client.RepoPlacementAutomatic, ""); r.JSON200 == nil || r.JSON200.Folder != nil || r.JSON200.Mode != client.RepoPlacementAutomatic {
		t.Fatalf("clearing: %d %s", r.StatusCode(), r.Body)
	}
	for i, f := range storedFolders(t, pool) {
		if f != "" {
			t.Errorf("event %d still holds %q after clearing", i, f)
		}
	}
	// The next one, then the runner is revoked: its folders go with it, from the log and the read model.
	if r := setPlacement(t, anna, runner.Id, web, client.RepoPlacementFolder, "/srv/other"); r.JSON200 == nil {
		t.Fatalf("set again: %s", r.Body)
	}
	if got := storedFolders(t, pool); got[len(got)-1] != "/srv/other" || placementRows(t, pool) == 0 {
		t.Fatalf("before revoking: %q", got)
	}
	if r, _ := anna.RevokeRunnerWithResponse(ctx, runner.Id); r.StatusCode() != 204 {
		t.Fatalf("revoke_runner: %s", r.Body)
	}
	for i, f := range storedFolders(t, pool) {
		if f != "" {
			t.Errorf("event %d still holds %q after the runner was revoked", i, f)
		}
	}
	if n := placementRows(t, pool); n != 0 {
		t.Errorf("%d placements remain for a revoked runner", n)
	}
	if r := listPlacements(t, anna, runner.Id); r.StatusCode() != 404 {
		t.Errorf("a revoked runner's placements: %d %s", r.StatusCode(), r.Body)
	}

	// Streams: the others never saw a placement; they would have before the marker message.
	post(t, bob, "dev", "bob marker")
	post(t, annasAgent, "dev", "agent marker")
	for name, c := range map[string]struct {
		ch     <-chan client.Event
		marker string
	}{"bob": {bobStream, "bob marker"}, "anna's agent": {agentStream, "agent marker"}} {
		for _, e := range seenUntil(t, c.ch, c.marker) {
			raw, _ := json.Marshal(e)
			if strings.HasPrefix(e.Type, "runner.repo_placement") || strings.Contains(string(raw), "/srv/") || strings.Contains(string(raw), "/Users/anna") {
				t.Errorf("%s saw %s", name, raw)
			}
		}
	}
	// The owner saw the changes, with their redactions only in the log (what was streamed stays what it was).
	if e := next(t, annaStream); !strings.HasPrefix(e.Type, "runner.repo_placement") {
		t.Errorf("the owner's stream after the first: %+v", e)
	}
}
