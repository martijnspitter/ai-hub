package server_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func addMemory(t *testing.T, c *client.ClientWithResponses, text string) client.MemoryEntry {
	t.Helper()
	r, err := c.AddMemoryEntryWithResponse(context.Background(), &client.AddMemoryEntryParams{IdempotencyKey: key()}, client.MemoryEntryRequest{Text: text})
	if err != nil || r.JSON201 == nil {
		t.Fatalf("add_memory_entry: %v %d %s", err, r.StatusCode(), r.Body)
	}
	return *r.JSON201
}

func listMemory(t *testing.T, c *client.ClientWithResponses) []client.MemoryEntry {
	t.Helper()
	r, err := c.ListMemoryWithResponse(context.Background(), &client.ListMemoryParams{})
	if err != nil || r.JSON200 == nil {
		t.Fatalf("list_memory: %v %d %s", err, r.StatusCode(), r.Body)
	}
	return r.JSON200.Data
}

func TestAgentMemoryIsReadAndWrittenByTheUnitOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	pool := openPool(t, databaseURL)
	anna, annaMe := signIn(t, base, "anna@acme.test", "Anna", false)
	annasAgent, _ := signIn(t, base, "anna@acme.test", "Anna", true)
	bob, _ := signIn(t, base, "bob@acme.test", "Bob", false)
	bobsAgent, _ := signIn(t, base, "bob@acme.test", "Bob", true)

	// The owner and the agent write the same memory; each is the author of their own entries.
	byOwner := addMemory(t, anna, "Anna prefers short answers. ZEBRA-OWNER")
	byAgent := addMemory(t, annasAgent, "The deploy runs from the ops channel. ZEBRA-AGENT")
	if byOwner.Author.Id != annaMe.User.Id || byAgent.Author.Id != annaMe.Agent.Id || byOwner.Version != 1 {
		t.Fatalf("authors: %+v %+v", byOwner.Author, byAgent.Author)
	}
	for name, c := range map[string]*client.ClientWithResponses{"owner": anna, "agent": annasAgent} {
		if got := listMemory(t, c); len(got) != 2 || got[0].Id != byOwner.Id || got[1].Id != byAgent.Id {
			t.Fatalf("%s reads: %+v", name, got)
		}
	}

	// Nobody else reads or changes it: Bob and his agent have a memory of their own.
	for name, c := range map[string]*client.ClientWithResponses{"bob": bob, "bob's agent": bobsAgent} {
		if got := listMemory(t, c); len(got) != 0 {
			t.Fatalf("%s reads Anna's memory: %+v", name, got)
		}
		if r, _ := c.DeleteMemoryEntryWithResponse(ctx, byOwner.Id, &client.DeleteMemoryEntryParams{IdempotencyKey: key()}); r.StatusCode() != http.StatusNotFound {
			t.Fatalf("%s deleting Anna's entry: %d", name, r.StatusCode())
		}
		r, _ := c.EditMemoryEntryWithResponse(ctx, byOwner.Id, &client.EditMemoryEntryParams{IfMatch: `"1"`, IdempotencyKey: key()}, client.MemoryEntryRequest{Text: "mine now"})
		if r.StatusCode() != http.StatusNotFound {
			t.Fatalf("%s editing Anna's entry: %d", name, r.StatusCode())
		}
	}

	// Correcting needs the current version; either of the unit may correct any entry.
	edit := func(c *client.ClientWithResponses, id, ifMatch, text string) *client.EditMemoryEntryResponse {
		r, err := c.EditMemoryEntryWithResponse(ctx, id, &client.EditMemoryEntryParams{IfMatch: ifMatch, IdempotencyKey: key()}, client.MemoryEntryRequest{Text: text})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := edit(annasAgent, byOwner.Id, `"1"`, "Anna prefers short answers and reviews migrations first. ZEBRA-EDIT"); r.JSON200 == nil || r.JSON200.Version != 2 || r.JSON200.Author.Id != annaMe.User.Id {
		t.Fatalf("the agent correcting the owner's entry: %d %s", r.StatusCode(), r.Body)
	}
	if r := edit(anna, byOwner.Id, `"1"`, "stale"); r.StatusCode() != http.StatusPreconditionFailed || r.ApplicationproblemJSONDefault.Code != "memory_version_mismatch" {
		t.Fatalf("a stale edit: %d %s", r.StatusCode(), r.Body)
	}
	if r := edit(anna, byOwner.Id, "nonsense", "x"); r.StatusCode() != http.StatusUnprocessableEntity && r.StatusCode() != http.StatusBadRequest {
		t.Fatalf("a bad If-Match: %d", r.StatusCode())
	}

	// The secret guard and the text rules apply.
	if r, _ := annasAgent.AddMemoryEntryWithResponse(ctx, &client.AddMemoryEntryParams{IdempotencyKey: key()},
		client.MemoryEntryRequest{Text: "my token is hubt_" + strings.Repeat("a1b", 15)[:43]}); r.StatusCode() != http.StatusUnprocessableEntity && r.StatusCode() != http.StatusBadRequest {
		t.Fatalf("a secret in memory: %d", r.StatusCode())
	}
	if r, _ := anna.AddMemoryEntryWithResponse(ctx, &client.AddMemoryEntryParams{IdempotencyKey: key()}, client.MemoryEntryRequest{Text: "  "}); r.StatusCode() >= 500 || r.StatusCode() < 400 {
		t.Fatalf("an empty entry: %d", r.StatusCode())
	}

	// Removing an entry redacts what it said from the event log too, and a rebuild keeps it gone.
	readText := func(word string) int {
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM events WHERE payload::text LIKE '%' || $1 || '%'`, word).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if readText("ZEBRA-OWNER") != 1 || readText("ZEBRA-EDIT") != 1 {
		t.Fatalf("the log should hold the entry before removal: %d %d", readText("ZEBRA-OWNER"), readText("ZEBRA-EDIT"))
	}
	if r, _ := annasAgent.DeleteMemoryEntryWithResponse(ctx, byOwner.Id, &client.DeleteMemoryEntryParams{IdempotencyKey: key()}); r.StatusCode() != http.StatusNoContent {
		t.Fatalf("delete_memory_entry: %d %s", r.StatusCode(), r.Body)
	}
	if readText("ZEBRA-OWNER") != 0 || readText("ZEBRA-EDIT") != 0 || readText("ZEBRA-AGENT") != 1 {
		t.Fatalf("after removal the log holds %d %d %d", readText("ZEBRA-OWNER"), readText("ZEBRA-EDIT"), readText("ZEBRA-AGENT"))
	}
	if got := listMemory(t, anna); len(got) != 1 || got[0].Id != byAgent.Id {
		t.Fatalf("after removal: %+v", got)
	}
	if r, _ := anna.DeleteMemoryEntryWithResponse(ctx, byOwner.Id, &client.DeleteMemoryEntryParams{IdempotencyKey: key()}); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("removing a removed entry: %d", r.StatusCode())
	}
	before := readModels(t, pool)
	if r := rebuild(t, anna, "all"); r.StatusCode() != http.StatusOK && r.StatusCode() != http.StatusNoContent {
		t.Fatalf("rebuild: %d %s", r.StatusCode(), r.Body)
	}
	if got := readModels(t, pool); got["agent_memory_entries"] != before["agent_memory_entries"] {
		t.Fatalf("rebuilt memory differs:\n%s\n%s", got["agent_memory_entries"], before["agent_memory_entries"])
	}
}
