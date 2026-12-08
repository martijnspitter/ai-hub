package server_test

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strconv"
	"strings"
	"testing"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// browser is a web app's view of the hub: the generated client with a cookie jar and, optionally, the CSRF header.
type browser struct {
	jar  *cookiejar.Jar
	http *http.Client
	base string
}

func newBrowser(t *testing.T, base string) *browser {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &browser{jar: jar, http: &http.Client{Jar: jar}, base: base}
}

// api returns a client that sends the browser's cookies, and Hub-CSRF: 1 when csrf is set.
func (b *browser) api(t *testing.T, csrf bool, extra ...client.ClientOption) *client.ClientWithResponses {
	t.Helper()
	opts := append([]client.ClientOption{client.WithHTTPClient(b.http), client.WithRequestEditorFn(func(_ context.Context, req *http.Request) error {
		if csrf {
			req.Header.Set("Hub-CSRF", "1")
		}
		return nil
	})}, extra...)
	c, err := client.NewClientWithResponses(b.base+"/v1", opts...)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func (b *browser) sessionCookie(t *testing.T) *http.Cookie {
	t.Helper()
	u, _ := url.Parse(b.base + "/v1/events")
	for _, c := range b.jar.Cookies(u) {
		if c.Name == "hub_session" {
			return c
		}
	}
	return nil
}

func (b *browser) devLogin(t *testing.T, email, name string) client.Session {
	t.Helper()
	resp, err := b.api(t, true).CreateDevSessionWithResponse(context.Background(),
		client.DevSessionRequest{Email: openapi_types.Email(email), DisplayName: ptr(name)})
	if err != nil || resp.JSON201 == nil {
		t.Fatalf("create_dev_session: %v %s", err, resp.Body)
	}
	return *resp.JSON201
}

func TestWebSessionCookieAndCSRF(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	base := startServer(t, true)
	web := newBrowser(t, base)

	// Dev login sets an HttpOnly, SameSite=Lax cookie on /v1 (not Secure in dev mode) instead of returning a token.
	resp, err := web.api(t, false).CreateDevSessionWithResponse(ctx, client.DevSessionRequest{Email: "Anna@Acme.test", DisplayName: ptr("Anna")})
	if err != nil || resp.JSON201 == nil || resp.JSON201.Me.User.Email != "anna@acme.test" || resp.JSON201.Me.ActingAs.Handle != "anna" {
		t.Fatalf("create_dev_session: %v %s", err, resp.Body)
	}
	setCookie := resp.HTTPResponse.Header.Get("Set-Cookie")
	for _, want := range []string{"hub_session=hubt_", "Path=/v1", "HttpOnly", "SameSite=Lax", "Expires="} {
		if !strings.Contains(setCookie, want) {
			t.Fatalf("Set-Cookie %q lacks %q", setCookie, want)
		}
	}
	if strings.Contains(setCookie, "Secure") || strings.Contains(string(resp.Body), "hubt_") {
		t.Fatalf("dev session: Set-Cookie %q, body %s", setCookie, resp.Body)
	}

	// Safe requests need only the cookie.
	read := web.api(t, false)
	if me, _ := read.GetMeWithResponse(ctx, &client.GetMeParams{}); me.JSON200 == nil || me.JSON200.User.Handle != "anna" {
		t.Fatalf("get_me with the cookie: %d %s", me.StatusCode(), me.Body)
	}
	if boot, _ := read.GetBootstrapWithResponse(ctx, &client.GetBootstrapParams{}); boot.JSON200 == nil || boot.JSON200.Me.User.Handle != "anna" {
		t.Fatalf("get_bootstrap with the cookie: %d %s", boot.StatusCode(), boot.Body)
	}

	// Unsafe requests with the cookie need Hub-CSRF.
	forged, _ := read.CreateChannelWithResponse(ctx, &client.CreateChannelParams{IdempotencyKey: key()}, client.CreateChannelRequest{Name: "dev"})
	if p := forged.ApplicationproblemJSONDefault; forged.StatusCode() != 403 || p == nil || p.Code != "csrf_header_missing" || p.Hint == nil {
		t.Fatalf("unsafe request without Hub-CSRF: %d %s", forged.StatusCode(), forged.Body)
	}
	created, _ := web.api(t, true).CreateChannelWithResponse(ctx, &client.CreateChannelParams{IdempotencyKey: key()}, client.CreateChannelRequest{Name: "dev"})
	if created.JSON201 == nil || created.JSON201.CreatedBy.Handle != "anna" {
		t.Fatalf("unsafe request with Hub-CSRF: %d %s", created.StatusCode(), created.Body)
	}

	// A bearer token wins over the cookie and needs no CSRF header (it isn't sent by browsers on their own).
	bob := devToken(t, base, "bob@acme.test", "Bob")
	asBob := web.api(t, false, client.WithCredentials(client.Credentials{Token: bob}))
	joined, _ := asBob.JoinChannelWithResponse(ctx, "dev", &client.JoinChannelParams{IdempotencyKey: key()})
	if joined.JSON200 == nil || joined.JSON200.MemberCount != 2 {
		t.Fatalf("bearer + cookie: %d %s", joined.StatusCode(), joined.Body)
	}

	// Signing out needs the CSRF header too, revokes the session and clears the cookie.
	session := web.sessionCookie(t)
	if out, _ := read.DeleteSessionWithResponse(ctx, &client.DeleteSessionParams{}); out.StatusCode() != 403 {
		t.Fatalf("delete_session without Hub-CSRF: %d %s", out.StatusCode(), out.Body)
	}
	out, _ := web.api(t, true).DeleteSessionWithResponse(ctx, &client.DeleteSessionParams{})
	if cleared := out.HTTPResponse.Header.Get("Set-Cookie"); out.StatusCode() != 204 || !strings.Contains(cleared, "hub_session=;") ||
		!strings.Contains(cleared, "Max-Age=0") || web.sessionCookie(t) != nil {
		t.Fatalf("delete_session: %d, Set-Cookie %q", out.StatusCode(), cleared)
	}
	if me, _ := asBob.GetMeWithResponse(ctx, &client.GetMeParams{}); me.JSON200 == nil || me.JSON200.User.Handle != "bob" {
		t.Fatalf("signing out of the web must not revoke a bearer token: %d %s", me.StatusCode(), me.Body)
	}

	// The revoked cookie counts as signed out: protected operations fail, public ones (signing in again) work.
	stale := newBrowser(t, base)
	u, _ := url.Parse(base + "/v1/")
	stale.jar.SetCookies(u, []*http.Cookie{session})
	if me, _ := stale.api(t, false).GetMeWithResponse(ctx, &client.GetMeParams{}); me.StatusCode() != 401 {
		t.Fatalf("revoked session: %d %s", me.StatusCode(), me.Body)
	}
	if info, _ := stale.api(t, false).GetServerInfoWithResponse(ctx); info.JSON200 == nil {
		t.Fatalf("public operation with a stale cookie: %d %s", info.StatusCode(), info.Body)
	}
	again := stale.devLogin(t, "anna@acme.test", "Anna")
	if again.Me.User.Handle != "anna" || stale.sessionCookie(t).Value == session.Value {
		t.Fatalf("signing in again: %+v", again.Me)
	}
}

func TestDevSessionIsOffOutsideDevMode(t *testing.T) {
	t.Parallel()
	web := newBrowser(t, startServer(t, false))
	resp, _ := web.api(t, true).CreateDevSessionWithResponse(context.Background(), client.DevSessionRequest{Email: "anna@acme.test"})
	if resp.StatusCode() != 404 || resp.ApplicationproblemJSONDefault.Code != "dev_login_disabled" || web.sessionCookie(t) != nil {
		t.Fatalf("dev session outside dev mode: %d %s", resp.StatusCode(), resp.Body)
	}
}

// Browsers' EventSource can't send Authorization: the stream must work with the session cookie alone.
func TestEventStreamWithSessionCookie(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	base := startServer(t, true)
	web := newBrowser(t, base)
	web.devLogin(t, "anna@acme.test", "Anna")
	seq := bootstrapSeq(t, web.api(t, false))

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/events?after="+strconv.FormatInt(seq, 10), http.NoBody)
	req.Header.Set("Accept", "text/event-stream")
	resp, err := web.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("GET /v1/events with the cookie: %d %s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	events := make(chan client.Event, 10)
	go func() {
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			if data, ok := strings.CutPrefix(scanner.Text(), "data: "); ok {
				var e client.Event
				if json.Unmarshal([]byte(data), &e) == nil {
					events <- e
				}
			}
		}
	}()

	bob, _ := signIn(t, base, "bob@acme.test", "Bob", true)
	createChannel(t, bob, "dev")
	root := post(t, bob, "dev", "Posted by an agent, seen in the browser.")
	for {
		e := next(t, events)
		if e.Type != "message.posted" {
			continue
		}
		if e.Payload["message_id"] != root.Id || e.Actor.Handle != "bob/agent" || e.Via == nil || *e.Via.Harness != "claude-code" {
			t.Fatalf("message.posted: %+v", e)
		}
		return
	}
}
