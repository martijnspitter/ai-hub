package server_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	identitydomain "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/domain"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/db"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/eventstore"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// allowListSeqs reads a stream until org.named and returns the seqs of the org.allow_list_changed events it carried.
func allowListSeqs(t *testing.T, frames <-chan sseFrame) []int64 {
	t.Helper()
	var seqs []int64
	timeout := time.After(30 * time.Second)
	for {
		select {
		case f, ok := <-frames:
			if !ok {
				t.Fatal("stream closed before org.named")
			}
			switch f.data.Type {
			case "org.allow_list_changed":
				seqs = append(seqs, f.data.Seq)
			case "org.named":
				return seqs
			}
		case <-timeout:
			t.Fatal("timed out waiting for org.named")
		}
	}
}

// #860, ADR-0035 decisions 5, 7 and 9: the allow-list holds emails, which only admins read. Its event reaches an admin
// with a person token and nobody else (not a member, not an admin's own agent, whom get_org_settings refuses too), on
// the live stream and on every catch-up from a cursor, for the events stored before the rule as well. The audit log
// is unchanged, and org.named still reaches everyone.
func TestOnlyAdminsReceiveTheAllowListsEvent(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	databaseURL := testpg.Database(t)
	base, _ := startServerOn(t, true, databaseURL)
	anna, annaMe := signIn(t, base, "anna@acme.test", "Anna", false) // the first person is an admin
	_, carolMe := signIn(t, base, "carol@acme.test", "Carol", false)
	tokens := map[string]string{
		"anna": devToken(t, base, "anna@acme.test", "Anna"), "bob": devToken(t, base, "bob@acme.test", "Bob"),
		"carol": devToken(t, base, "carol@acme.test", "Carol"),
	}
	tokens["anna's agent"] = agentToken(t, base, tokens["anna"])
	tokens["bob's agent"] = agentToken(t, base, tokens["bob"])
	if r, _ := anna.SetUserRoleWithResponse(ctx, carolMe.User.Id, &client.SetUserRoleParams{IdempotencyKey: key()},
		client.SetUserRoleRequest{Role: client.SetRoleAdmin}); r.JSON200 == nil {
		t.Fatalf("set_user_role: %s", r.Body)
	}

	// Two events stored the way earlier releases stored the allow-list's change: org-wide, and in the acting admin's unit.
	pool, err := db.Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	legacy := identitydomain.OrgAllowListChanged{Domains: []string{"acme.test"}, Emails: []string{"old@partner.test"}, BeforeDomains: []string{}, BeforeEmails: []string{}}
	_, err = eventstore.Execute(ctx, eventstore.New(pool, eventstore.Options{}), eventstore.Command{ActorID: annaMe.User.Id, Operation: "test"},
		func(context.Context, pgx.Tx) (eventstore.Decision[string], error) {
			return eventstore.Decision[string]{Events: []eventstore.NewEvent{
				{Subject: "org", Scope: "org", Data: legacy}, {Subject: "org", Scope: "actor:" + annaMe.User.Id, Data: legacy},
			}}, nil
		})
	if err != nil {
		t.Fatal(err)
	}
	// The change through the API, then the name, which ends every reader's wait.
	if r := orgChange(anna, `"0"`, client.SetOrgRequest{Emails: &[]string{"dave@partner.test", "anna@acme.test"}}); r.JSON200 == nil {
		t.Fatalf("allow-list: %d %s", r.StatusCode(), r.Body)
	}
	if r := orgChange(anna, `"1"`, client.SetOrgRequest{Name: ptr("Acme")}); r.JSON200 == nil {
		t.Fatalf("name: %d %s", r.StatusCode(), r.Body)
	}

	// Replay from the start and catch-up from a cursor, with a header and with a query, for every reader.
	for who, want := range map[string]int{"anna": 3, "carol": 3, "bob": 0, "bob's agent": 0, "anna's agent": 0} {
		for _, from := range []struct{ query, lastEventID string }{{"?after=0", ""}, {"", "0"}} {
			resp, frames := openStream(t, ctx, base, tokens[who], from.query, from.lastEventID)
			if got := allowListSeqs(t, frames); len(got) != want {
				t.Errorf("%s (%s%s) received %d org.allow_list_changed events, want %d", who, from.query, from.lastEventID, len(got), want)
			}
			resp.Body.Close()
		}
	}

	// A live stream: an admin demoted mid-stream stops receiving it.
	resp, carol := openStream(t, ctx, base, tokens["carol"], "", "")
	defer resp.Body.Close()
	if r, _ := anna.SetUserRoleWithResponse(ctx, carolMe.User.Id, &client.SetUserRoleParams{IdempotencyKey: key()},
		client.SetUserRoleRequest{Role: client.SetRoleMember}); r.JSON200 == nil {
		t.Fatalf("set_user_role: %s", r.Body)
	}
	if r := orgChange(anna, `"2"`, client.SetOrgRequest{Emails: &[]string{"anna@acme.test"}}); r.JSON200 == nil {
		t.Fatalf("allow-list: %d %s", r.StatusCode(), r.Body)
	}
	if r := orgChange(anna, `"3"`, client.SetOrgRequest{Name: ptr("Acme Inc")}); r.JSON200 == nil {
		t.Fatalf("name: %d %s", r.StatusCode(), r.Body)
	}
	if got := allowListSeqs(t, carol); len(got) != 0 {
		t.Errorf("a demoted admin's live stream carried the allow-list: %v", got)
	}

	// The audit log, which reads by type, still has every change with its lists.
	al, _ := anna.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{})
	if al.JSON200 == nil || !strings.Contains(string(al.Body), "dave@partner.test") || strings.Count(string(al.Body), "org.allow_list_changed") < 4 {
		t.Fatalf("audit log: %s", al.Body)
	}
}
