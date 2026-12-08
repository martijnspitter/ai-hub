package server_test

import (
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/google/googletest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// ADR-0035 (#261): the Org's name and allow-list live in the database, an admin changes them with a person token, and
// sign-in reads the effective list every time.

// webSignIn signs an account in with Google through the web flow and returns a client acting with the session cookie,
// or the login_error the hub redirected to.
func webSignIn(t *testing.T, base string, fake *googletest.Fake, a googletest.Account) (*client.ClientWithResponses, string) {
	t.Helper()
	start := visit(t, base+"/v1/auth/google/start")
	fake.SignInAs(a)
	callback := visit(t, start.Header.Get("Location")).Header.Get("Location")
	done := visit(t, callback, cookieOf(t, start))
	if done.Header.Get("Location") != "/" {
		return nil, done.Header.Get("Location")
	}
	cookie := cookieOf(t, done)
	edit := func(_ context.Context, req *http.Request) error {
		req.AddCookie(cookie)
		req.Header.Set("Hub-CSRF", "1")
		return nil
	}
	c, err := client.NewClientWithResponses(base+"/v1", client.WithRequestEditorFn(edit))
	if err != nil {
		t.Fatal(err)
	}
	return c, ""
}

func orgChange(c *client.ClientWithResponses, ifMatch string, req client.SetOrgRequest) *client.SetOrgResponse {
	r, _ := c.SetOrgWithResponse(context.Background(), &client.SetOrgParams{IfMatch: ifMatch, IdempotencyKey: key()}, req)
	return r
}

func TestAdminsEditTheOrgAndSignInFollows(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	fake := googletest.New(t)
	base := startGoogleHubAllowing(t, false, fake, nil) // no environment list: the database's decides
	anon := api(t, base, client.Credentials{})

	annaAccount := googletest.Account{Subject: "g-anna", Email: "anna@acme.test", EmailVerified: true, Name: "Anna Smith", HostedDomain: "acme.test"}
	bobAccount := googletest.Account{Subject: "g-bob", Email: "bob@acme.test", EmailVerified: true, Name: "Bob Jones", HostedDomain: "acme.test"}
	eveAccount := googletest.Account{Subject: "g-eve", Email: "eve@evil.test", EmailVerified: true, Name: "Eve"}

	anna, _ := webSignIn(t, base, fake, annaAccount) // the first person, an admin
	bob, _ := webSignIn(t, base, fake, bobAccount)
	if anna == nil || bob == nil {
		t.Fatal("anna and bob could not sign in")
	}

	// Public: the name only, and an empty one until an admin names the Org.
	if r, _ := anon.GetOrgWithResponse(ctx); r.JSON200 == nil || r.JSON200.Name != "" {
		t.Fatalf("get_org before naming: %s", r.Body)
	}
	if r, _ := anna.GetOrgSettingsWithResponse(ctx); r.JSON200 == nil || r.JSON200.Version != 0 || r.JSON200.NameSource != client.Default ||
		r.JSON200.AllowListSource != client.Default || r.JSON200.UnmatchedPeople != 0 {
		t.Fatalf("get_org_settings of a new hub: %s", r.Body)
	}

	set := orgChange(anna, `"0"`, client.SetOrgRequest{Name: ptr("Acme"), Domains: &[]string{"@Acme.test"}})
	if set.JSON200 == nil || set.JSON200.Name != "Acme" || set.JSON200.NameSource != client.Database || !slices.Equal(set.JSON200.Domains, []string{"acme.test"}) ||
		set.JSON200.AllowListSource != client.Database || set.JSON200.Version != 2 || set.JSON200.Seq == 0 {
		t.Fatalf("set_org: %d %s", set.StatusCode(), set.Body)
	}
	if r, _ := anon.GetOrgWithResponse(ctx); r.JSON200 == nil || r.JSON200.Name != "Acme" {
		t.Fatalf("get_org: %s", r.Body)
	}
	if body := publicOrgBody(t, base); body != `{"name":"Acme"}` {
		t.Fatalf("the public Org holds more than the name: %s", body)
	}

	// The list applies to the next sign-in at once (no restart).
	if _, refused := webSignIn(t, base, fake, eveAccount); refused != "/?login_error=sign_in_not_allowed" {
		t.Fatalf("eve with acme.test listed: %q", refused)
	}

	// Unchanged values record nothing; a stale If-Match is 412; a replayed key replays.
	if r := orgChange(anna, `"2"`, client.SetOrgRequest{Name: ptr("Acme")}); r.JSON200 == nil || r.JSON200.Seq != 0 || r.JSON200.Version != 2 {
		t.Fatalf("unchanged: %d %s", r.StatusCode(), r.Body)
	}
	if r := orgChange(anna, `"1"`, client.SetOrgRequest{Name: ptr("Other")}); r.StatusCode() != http.StatusPreconditionFailed || r.ApplicationproblemJSONDefault.Code != "org_version_mismatch" {
		t.Fatalf("stale: %d %s", r.StatusCode(), r.Body)
	}
	if r := orgChange(anna, `"x"`, client.SetOrgRequest{Name: ptr("Other")}); r.StatusCode() != http.StatusUnprocessableEntity || r.ApplicationproblemJSONDefault.Code != "invalid_if_match" {
		t.Fatalf("bad If-Match: %d %s", r.StatusCode(), r.Body)
	}
	k := key()
	params := &client.SetOrgParams{IfMatch: `"2"`, IdempotencyKey: k}
	first, _ := anna.SetOrgWithResponse(ctx, params, client.SetOrgRequest{Emails: &[]string{"carol@partner.test"}})
	again, _ := anna.SetOrgWithResponse(ctx, params, client.SetOrgRequest{Emails: &[]string{"carol@partner.test"}})
	if first.JSON200 == nil || again.JSON200 == nil || first.JSON200.Version != 3 || again.JSON200.Version != 3 || first.JSON200.Seq != again.JSON200.Seq {
		t.Fatalf("replay: %s / %s", first.Body, again.Body)
	}

	// The lock-out guards.
	if r := orgChange(anna, `"3"`, client.SetOrgRequest{Domains: &[]string{"other.test"}}); r.StatusCode() != http.StatusUnprocessableEntity || r.ApplicationproblemJSONDefault.Code != "allow_list_locks_you_out" {
		t.Fatalf("locking yourself out: %d %s", r.StatusCode(), r.Body)
	}
	if r := orgChange(anna, `"3"`, client.SetOrgRequest{Domains: &[]string{}, Emails: &[]string{}}); r.StatusCode() != http.StatusUnprocessableEntity || r.ApplicationproblemJSONDefault.Code != "allow_list_empty" {
		t.Fatalf("an empty list: %d %s", r.StatusCode(), r.Body)
	}

	// Removing the domain signs nobody out and deactivates nobody; it is counted, and their next sign-in is refused.
	removed := orgChange(anna, `"3"`, client.SetOrgRequest{Domains: &[]string{}, Emails: &[]string{"anna@acme.test"}})
	if removed.JSON200 == nil || removed.JSON200.UnmatchedPeople != 1 || removed.JSON200.Version != 4 {
		t.Fatalf("removing the domain: %d %s", removed.StatusCode(), removed.Body)
	}
	if r, _ := bob.GetMeWithResponse(ctx, &client.GetMeParams{}); r.JSON200 == nil {
		t.Fatalf("bob keeps his session: %d %s", r.StatusCode(), r.Body)
	}
	if _, refused := webSignIn(t, base, fake, bobAccount); refused != "/?login_error=sign_in_not_allowed" {
		t.Fatalf("bob's next sign-in: %q", refused)
	}
	if c, refused := webSignIn(t, base, fake, annaAccount); c == nil {
		t.Fatalf("anna is listed by email: %q", refused)
	}

	// A rebuild of the identity projection brings the settings back exactly (version included).
	before, _ := anna.GetOrgSettingsWithResponse(ctx)
	if r := rebuild(t, anna, "identity"); r.JSON200 == nil {
		t.Fatalf("rebuild: %s", r.Body)
	}
	if after, _ := anna.GetOrgSettingsWithResponse(ctx); after.JSON200 == nil || string(after.Body) != string(before.Body) {
		t.Fatalf("settings after a rebuild: %s, before %s", after.Body, before.Body)
	}

	// Members may not read or change it.
	if r, _ := bob.GetOrgSettingsWithResponse(ctx); r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault.Code != "admin_required" {
		t.Fatalf("a member reading: %d %s", r.StatusCode(), r.Body)
	}
	if r := orgChange(bob, `"4"`, client.SetOrgRequest{Name: ptr("Bob's")}); r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault.Code != "admin_required" {
		t.Fatalf("a member changing: %d %s", r.StatusCode(), r.Body)
	}

	// Both events are in the audit log, with the lists before and after.
	audit, _ := anna.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{Type: ptr("org.allow_list_changed")})
	if audit.JSON200 == nil || len(audit.JSON200.Data) != 3 {
		t.Fatalf("audit of org.allow_list_changed: %s", audit.Body)
	}
	newest := audit.JSON200.Data[0]
	if newest.Actor.Handle != "anna" || newest.Payload["before_emails"] == nil || newest.Payload["before_domains"] == nil {
		t.Fatalf("the audit entry: %+v %v", newest.Actor, newest.Payload)
	}
	if named, _ := anna.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{Type: ptr("org.named")}); named.JSON200 == nil || len(named.JSON200.Data) != 1 || named.JSON200.Data[0].Payload["name"] != "Acme" {
		t.Fatalf("audit of org.named: %s", named.Body)
	}
}

func publicOrgBody(t *testing.T, base string) string {
	t.Helper()
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, base+"/v1/org", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return strings.TrimSpace(string(b))
}

func TestOrgIsPersonOnlyAndAdminOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	annaSignIn, _ := api(t, base, client.Credentials{}).CreateDevTokenWithResponse(ctx, client.DevTokenRequest{Email: "anna@acme.test"})
	annasAgent := api(t, base, client.Credentials{Token: agentToken(t, base, annaSignIn.JSON201.Token)})
	anon := api(t, base, client.Credentials{})

	// The admin's own agent is refused (ADR-0027); so is a session token, which is an agent (and the spec says no scope).
	if r, _ := annasAgent.GetOrgSettingsWithResponse(ctx); r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault.Code != "person_only" {
		t.Fatalf("get_org_settings with an agent token: %d %s", r.StatusCode(), r.Body)
	}
	if r := orgChange(annasAgent, `"0"`, client.SetOrgRequest{Name: ptr("Mine")}); r.StatusCode() != http.StatusForbidden || r.ApplicationproblemJSONDefault.Code != "person_only" {
		t.Fatalf("set_org with an agent token: %d %s", r.StatusCode(), r.Body)
	}
	if r := orgChange(anon, `"0"`, client.SetOrgRequest{Name: ptr("Mine")}); r.StatusCode() != http.StatusUnauthorized {
		t.Fatalf("set_org anonymous: %d", r.StatusCode())
	}
	if r, _ := anon.GetOrgWithResponse(ctx); r.JSON200 == nil {
		t.Fatalf("get_org is public: %d", r.StatusCode())
	}
}

func TestTheEnvironmentsAllowListWins(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base, _ := startServerWith(t, true, testpg.Database(t), func(c *config.Config) {
		c.Auth.AllowedDomains = []string{"acme.test"}
	})
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false)

	// Name: the database's, fine. Allow-list: the environment's, read-only.
	if r := orgChange(anna, `"0"`, client.SetOrgRequest{Name: ptr("Acme")}); r.JSON200 == nil {
		t.Fatalf("naming under an environment list: %d %s", r.StatusCode(), r.Body)
	}
	if r := orgChange(anna, `"1"`, client.SetOrgRequest{Domains: &[]string{"other.test"}}); r.StatusCode() != http.StatusConflict || r.ApplicationproblemJSONDefault.Code != "org_setting_env_locked" {
		t.Fatalf("changing the list: %d %s", r.StatusCode(), r.Body)
	}
	s, _ := anna.GetOrgSettingsWithResponse(ctx)
	if s.JSON200 == nil || s.JSON200.AllowListSource != client.Env || !slices.Equal(s.JSON200.Domains, []string{"acme.test"}) || s.JSON200.NameSource != client.Database {
		t.Fatalf("get_org_settings: %s", s.Body)
	}
}

// ADR-0035 decisions 7 and 9: the allow-list (emails included) never reaches a member; the name is public.
func TestMembersNeverReceiveTheAllowListOnTheStream(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	base := startServer(t, true)
	anna, _ := signIn(t, base, "anna@acme.test", "Anna", false) // first person: admin
	bobToken := devToken(t, base, "bob@acme.test", "Bob")

	resp, frames := openStream(t, ctx, base, bobToken, "?after=0", "")
	defer resp.Body.Close()

	if r := orgChange(anna, `"0"`, client.SetOrgRequest{Emails: &[]string{"carol@partner.test", "anna@acme.test"}}); r.JSON200 == nil {
		t.Fatalf("allow-list: %d %s", r.StatusCode(), r.Body)
	}
	if r := orgChange(anna, `"1"`, client.SetOrgRequest{Name: ptr("Acme")}); r.JSON200 == nil {
		t.Fatalf("name: %d %s", r.StatusCode(), r.Body)
	}
	for {
		select {
		case f, ok := <-frames:
			if !ok {
				t.Fatal("stream closed before org.named")
			}
			switch f.data.Type {
			case "org.allow_list_changed":
				t.Fatalf("a member's stream carried the allow-list: %+v", f.data)
			case "org.named":
				// Admins still see the change in the audit log.
				al, _ := anna.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{})
				if al.JSON200 == nil || !strings.Contains(string(al.Body), "org.allow_list_changed") {
					t.Fatalf("audit log: %s", al.Body)
				}
				return
			}
		case <-ctx.Done():
			t.Fatal("timed out waiting for org.named")
		}
	}
}
