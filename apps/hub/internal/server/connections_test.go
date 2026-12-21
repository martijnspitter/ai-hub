package server_test

import (
	"bytes"
	"context"
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	connectionsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretbox"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/testpg"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

const (
	testAppID          = 123456
	testInstallationID = 7890123
	testWebhookSecret  = "example-webhook-secret-0123456789"
)

// fakeGitHub is GitHub's API for these tests (no real network): it issues an installation token only to a JWT signed RS256
// by the App's private key for the right App id.
type fakeGitHub struct {
	*httptest.Server
	key    *rsa.PrivateKey
	pem    string
	tokens atomic.Int32
	reads  atomic.Int32 // reads of an item, with the installation token

	fileReads    atomic.Int32 // reads of a page of a pull request's files (#445)
	commitReads  atomic.Int32 // reads of a page of a commit and its files (#850)
	compareReads atomic.Int32 // reads of a page of a compare of two commits (#849)

	mu    sync.Mutex
	items map[string]string // API path (/repos/acme/web-app/pulls/812) → the JSON GitHub answers with
}

// setItem makes the fake answer a read of path with body; a path it doesn't know is a 404.
func (f *fakeGitHub) setItem(path, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.items == nil {
		f.items = map[string]string{}
	}
	f.items[path] = body
}

func newFakeGitHub(t *testing.T) *fakeGitHub {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeGitHub{key: key, pem: string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}))}
	f.Server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.Close)
	return f
}

func (f *fakeGitHub) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		f.mu.Lock()
		body, ok := f.items[r.URL.Path]
		f.mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer fake-installation-token" {
			http.Error(w, `{"message":"Bad credentials"}`, http.StatusUnauthorized)
			return
		}
		f.reads.Add(1)
		if !ok {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return
		}
		if strings.Contains(r.URL.Path, "/compare/") {
			f.compareReads.Add(1)
		}
		if strings.HasSuffix(r.URL.Path, "/files") { // a pull request's files come in pages, as GitHub's API gives them
			f.fileReads.Add(1)
			body = filesPage(body, r.URL.Query().Get("page"), r.URL.Query().Get("per_page"))
		}
		if commitPathRE.MatchString(r.URL.Path) && r.URL.Query().Get("per_page") != "" { // a commit repeats on every page, with a part of its files
			f.commitReads.Add(1)
			body = commitPage(body, r.URL.Query().Get("page"), r.URL.Query().Get("per_page"))
		}
		_, _ = io.WriteString(w, body)
		return
	}
	want := fmt.Sprintf("/app/installations/%d/access_tokens", testInstallationID)
	if r.Method != http.MethodPost || r.URL.Path != want || !f.validJWT(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")) {
		http.Error(w, `{"message":"Bad credentials"}`, http.StatusUnauthorized)
		return
	}
	f.tokens.Add(1)
	w.WriteHeader(http.StatusCreated)
	_, _ = io.WriteString(w, `{"token":"fake-installation-token","expires_at":"`+time.Now().Add(time.Hour).UTC().Format(time.RFC3339)+`"}`)
}

func (f *fakeGitHub) validJWT(token string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return false
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if rsa.VerifyPKCS1v15(&f.key.PublicKey, crypto.SHA256, sum[:], sig) != nil {
		return false
	}
	raw, _ := base64.RawURLEncoding.DecodeString(parts[1])
	var claims struct {
		Iss      string `json:"iss"`
		Iat, Exp int64
	}
	if json.Unmarshal(raw, &claims) != nil {
		return false
	}
	return claims.Iss == strconv.Itoa(testAppID) && claims.Exp-claims.Iat <= int64(10*time.Minute/time.Second)+60 && claims.Exp > time.Now().Unix()
}

type connectionsWorld struct {
	base       string
	pool       *pgxpool.Pool
	github     *fakeGitHub
	linear     *fakeLinear
	anna, bob  *client.ClientWithResponses
	annasAgent *client.ClientWithResponses
}

func newConnectionsWorld(t *testing.T, withMasterKey bool, opts ...server.Option) *connectionsWorld {
	t.Helper()
	w := &connectionsWorld{github: newFakeGitHub(t), linear: newFakeLinear(t)}
	databaseURL := testpg.Database(t)
	w.base, _ = startServerOptions(t, true, databaseURL, func(c *config.Config) {
		c.Secrets.GitHubAPIURL = w.github.URL
		c.Secrets.LinearAPIURL = w.linear.URL
		if withMasterKey {
			k, err := secretbox.Generate("k1")
			if err != nil {
				t.Fatal(err)
			}
			c.Secrets.MasterKey = secretbox.Format(k)
		}
	}, opts...)
	w.pool = openPool(t, databaseURL)
	w.anna, _ = signIn(t, w.base, "anna@acme.test", "Anna", false)
	w.annasAgent, _ = signIn(t, w.base, "anna@acme.test", "Anna", true)
	w.bob, _ = signIn(t, w.base, "bob@acme.test", "Bob", false)
	return w
}

func (w *connectionsWorld) setup(t *testing.T, c *client.ClientWithResponses) *client.CreateConnectionResponse {
	t.Helper()
	r, err := c.CreateConnectionWithResponse(context.Background(), &client.CreateConnectionParams{IdempotencyKey: key()}, client.CreateConnectionRequest{
		Kind: "github", AppId: ptr(int64(testAppID)), InstallationId: ptr(int64(testInstallationID)), PrivateKey: &w.github.pem, WebhookSecret: testWebhookSecret,
	})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func (w *connectionsWorld) connect(t *testing.T) client.Connection {
	t.Helper()
	r := w.setup(t, w.anna)
	if r.JSON201 == nil {
		t.Fatalf("create_connection: %d %s", r.StatusCode(), r.Body)
	}
	return *r.JSON201
}

// deliver posts a webhook as GitHub would: the raw body, signed with secret unless sig is given.
func (w *connectionsWorld) deliver(t *testing.T, event, delivery string, body []byte, secret, sig string) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, w.base+"/v1/webhooks/github", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-GitHub-Event", event)
	req.Header.Set("X-GitHub-Delivery", delivery)
	if sig == "" {
		sig = signBody([]byte(secret), body)
	}
	req.Header.Set("X-Hub-Signature-256", sig)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(out)
}

func signBody(secret, body []byte) string {
	mac := hmacSHA256(secret, body)
	return "sha256=" + fmt.Sprintf("%x", mac)
}

func (w *connectionsWorld) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := w.pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (w *connectionsWorld) received(t *testing.T) []map[string]any {
	t.Helper()
	rows, err := w.pool.Query(context.Background(), `SELECT payload FROM events WHERE type = 'connection.event_received' ORDER BY seq`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []map[string]any
	for rows.Next() {
		var p map[string]any
		if err := rows.Scan(&p); err != nil {
			t.Fatal(err)
		}
		out = append(out, p)
	}
	return out
}

func prBody(title string) []byte {
	b, _ := json.Marshal(map[string]any{
		"action": "opened", "number": 812,
		"pull_request": map[string]any{
			"number": 812, "title": title, "state": "open", "html_url": "https://github.example/acme/web-app/pull/812",
			"user": map[string]any{"login": "anna"}, "labels": []any{map[string]any{"name": "bug"}},
			"head": map[string]any{"ref": "eng-1234-login"}, "base": map[string]any{"ref": "main"},
			"body": "the body is not kept",
		},
		"repository": map[string]any{"full_name": "acme/web-app"}, "sender": map[string]any{"login": "bob"},
	})
	return b
}

func TestWithoutAConnectionNothingAnswersAndNothingIsFetched(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	status, body := w.deliver(t, "pull_request", "d-1", prBody("Fix the login"), testWebhookSecret, "")
	if status != http.StatusNotFound || !strings.Contains(body, `"not_found"`) {
		t.Fatalf("webhook without a connection: %d %s", status, body)
	}
	if w.count(t, `SELECT count(*) FROM events WHERE type LIKE 'connection.%'`) != 0 || w.github.tokens.Load() != 0 {
		t.Fatal("an inert hub wrote or fetched something")
	}
	if r, _ := w.anna.ListConnectionsWithResponse(context.Background(), &client.ListConnectionsParams{}); r.JSON200 == nil || len(r.JSON200.Data) != 0 {
		t.Fatalf("list: %d %s", r.StatusCode(), r.Body)
	}
}

func TestSettingUpAConnectionNeedsAMasterKey(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, false)
	r := w.setup(t, w.anna)
	if r.StatusCode() != http.StatusConflict || r.ApplicationproblemJSONDefault == nil || r.ApplicationproblemJSONDefault.Code != "master_key_missing" ||
		r.ApplicationproblemJSONDefault.Hint == nil || !strings.Contains(*r.ApplicationproblemJSONDefault.Hint, "HUB_MASTER_KEY") {
		t.Fatalf("without a master key: %d %s", r.StatusCode(), r.Body)
	}
	if w.count(t, `SELECT count(*) FROM connection_secrets`) != 0 || w.github.tokens.Load() != 0 {
		t.Fatal("something was stored or fetched without a master key")
	}
}

func TestOnlyAnAdminPersonManagesConnections(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newConnectionsWorld(t, true)
	created := w.connect(t)
	for name, c := range map[string]*client.ClientWithResponses{"member": w.bob, "agent": w.annasAgent} {
		wantCode := "admin_required"
		if name == "agent" {
			wantCode = "person_only"
		}
		checks := map[string]func() (int, string){
			"create": func() (int, string) {
				r := w.setup(t, c)
				return r.StatusCode(), connProblemCode(r.ApplicationproblemJSONDefault)
			},
			"get": func() (int, string) {
				r, _ := c.GetConnectionWithResponse(ctx, created.Id)
				return r.StatusCode(), connProblemCode(r.ApplicationproblemJSONDefault)
			},
			"list": func() (int, string) {
				r, _ := c.ListConnectionsWithResponse(ctx, &client.ListConnectionsParams{})
				return r.StatusCode(), connProblemCode(r.ApplicationproblemJSONDefault)
			},
			"revoke": func() (int, string) {
				r, _ := c.RevokeConnectionWithResponse(ctx, created.Id, &client.RevokeConnectionParams{IdempotencyKey: key()})
				return r.StatusCode(), connProblemCode(r.ApplicationproblemJSONDefault)
			},
		}
		for op, call := range checks {
			if status, code := call(); status != http.StatusForbidden || code != wantCode {
				t.Errorf("%s %s: %d %s, want 403 %s", name, op, status, code, wantCode)
			}
		}
	}
	if got, _ := w.anna.GetConnectionWithResponse(ctx, created.Id); got.JSON200 == nil || got.JSON200.Status != "active" {
		t.Fatalf("the refused calls changed something: %s", got.Body)
	}
}

func connProblemCode(p *client.Problem) string {
	if p == nil {
		return ""
	}
	return p.Code
}

func TestTheConnectionKeepsItsSecretsEncryptedAndOutOfEverythingElse(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newConnectionsWorld(t, true)
	c := w.connect(t)
	if c.Kind != "github" || c.Status != "active" || c.AppId != testAppID || c.InstallationId != testInstallationID || w.github.tokens.Load() != 1 {
		t.Fatalf("connection %+v, fetched %d times (the credentials are verified once)", c, w.github.tokens.Load())
	}
	got, _ := w.anna.GetConnectionWithResponse(ctx, c.Id)
	list, _ := w.anna.ListConnectionsWithResponse(ctx, &client.ListConnectionsParams{})
	audit, _ := w.anna.ListAuditLogWithResponse(ctx, &client.ListAuditLogParams{Type: ptr("connection.created")})
	for name, body := range map[string][]byte{"get": got.Body, "list": list.Body, "audit": audit.Body} {
		if bytes.Contains(body, []byte("PRIVATE KEY")) || bytes.Contains(body, []byte(testWebhookSecret)) {
			t.Errorf("%s shows a secret: %s", name, body)
		}
	}
	if audit.JSON200 == nil || len(audit.JSON200.Data) != 1 || audit.JSON200.Data[0].Actor.Handle != "anna" {
		t.Fatalf("the audit log says who set it up: %s", audit.Body)
	}
	// Stored encrypted, with the master key's id, and in no event.
	rows, err := w.pool.Query(ctx, `SELECT name, key_id, wrapped_key, ciphertext FROM connection_secrets WHERE connection_id = $1`, c.Id)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for rows.Next() {
		var name, keyID string
		var wrapped, sealed []byte
		if err := rows.Scan(&name, &keyID, &wrapped, &sealed); err != nil {
			t.Fatal(err)
		}
		n++
		if keyID != "k1" || bytes.Contains(sealed, []byte(testWebhookSecret)) || bytes.Contains(sealed, []byte("PRIVATE KEY")) || bytes.Contains(wrapped, []byte("PRIVATE KEY")) {
			t.Errorf("secret %s is not encrypted: key %q", name, keyID)
		}
	}
	rows.Close()
	if n != 2 {
		t.Fatalf("stored %d secrets, want the private key and the webhook secret", n)
	}
	if w.count(t, `SELECT count(*) FROM events WHERE payload::text LIKE '%PRIVATE KEY%' OR payload::text LIKE '%'||$1||'%'`, testWebhookSecret) != 0 {
		t.Fatal("a secret is in an event")
	}
	// One per service.
	if r := w.setup(t, w.anna); r.StatusCode() != http.StatusConflict || connProblemCode(r.ApplicationproblemJSONDefault) != "connection_exists" {
		t.Fatalf("a second connection: %d %s", r.StatusCode(), r.Body)
	}
	if w.count(t, `SELECT count(*) FROM connection_secrets`) != 2 {
		t.Fatal("a refused second setup left its secrets behind")
	}
}

func TestACreateThatGitHubRefusesStoresNothing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newConnectionsWorld(t, true)
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	wrongKey := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(other)}))
	cases := map[string]client.CreateConnectionRequest{
		"a key GitHub doesn't know": {Kind: "github", AppId: ptr(int64(testAppID)), InstallationId: ptr(int64(testInstallationID)), PrivateKey: &wrongKey, WebhookSecret: testWebhookSecret},
		"not a PEM key":             {Kind: "github", AppId: ptr(int64(testAppID)), InstallationId: ptr(int64(testInstallationID)), PrivateKey: ptr("nonsense"), WebhookSecret: testWebhookSecret},
		"a short webhook secret":    {Kind: "github", AppId: ptr(int64(testAppID)), InstallationId: ptr(int64(testInstallationID)), PrivateKey: &w.github.pem, WebhookSecret: "short"},
		"another App":               {Kind: "github", AppId: ptr(int64(1)), InstallationId: ptr(int64(testInstallationID)), PrivateKey: &w.github.pem, WebhookSecret: testWebhookSecret},
		"an unknown kind":           {Kind: "gitlab", AppId: ptr(int64(testAppID)), InstallationId: ptr(int64(testInstallationID)), PrivateKey: &w.github.pem, WebhookSecret: testWebhookSecret},
	}
	want := map[string]string{
		"a key GitHub doesn't know": "connection_unverified", "not a PEM key": "invalid_private_key", "a short webhook secret": "invalid_webhook_secret",
		"another App": "connection_unverified", "an unknown kind": "invalid_connection_kind",
	}
	for name, body := range cases {
		r, _ := w.anna.CreateConnectionWithResponse(ctx, &client.CreateConnectionParams{IdempotencyKey: key()}, body)
		if r.StatusCode() != http.StatusUnprocessableEntity || connProblemCode(r.ApplicationproblemJSONDefault) != want[name] {
			t.Errorf("%s: %d %s, want 422 %s", name, r.StatusCode(), r.Body, want[name])
		}
	}
	if w.count(t, `SELECT count(*) FROM connection_secrets`)+w.count(t, `SELECT count(*) FROM connections`) != 0 {
		t.Fatal("a refused setup stored something")
	}
}

func TestAValidDeliveryIsRecordedOnceAndAReplayIsRefused(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	c := w.connect(t)
	body := prBody("Fix the login")
	if status, out := w.deliver(t, "pull_request", "delivery-1", body, testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("valid delivery: %d %s", status, out)
	}
	got := w.received(t)
	if len(got) != 1 {
		t.Fatalf("recorded %d events, want 1", len(got))
	}
	e := got[0]
	if e["connection_id"] != c.Id || e["source"] != "github" || e["delivery_id"] != "delivery-1" || e["event"] != "pull_request" || e["action"] != "opened" ||
		e["repository"] != "acme/web-app" || e["number"] != float64(812) || e["title"] != "Fix the login" || e["head_branch"] != "eng-1234-login" ||
		e["author"] != "anna" || e["sender"] != "bob" || fmt.Sprint(e["labels"]) != "[bug]" || fmt.Sprint(e["withheld"]) != "[]" {
		t.Fatalf("payload %v", e)
	}
	if strings.Contains(fmt.Sprint(e), "the body is not kept") {
		t.Fatal("the PR's body was stored")
	}
	if w.count(t, `SELECT count(*) FROM events WHERE type = 'connection.event_received' AND actor_id = 'system' AND scope = 'internal'`) != 1 {
		t.Fatal("a delivery is the hub's own event, in the internal scope")
	}
	// The same delivery id again, even with a valid signature: a replay.
	status, out := w.deliver(t, "pull_request", "delivery-1", body, testWebhookSecret, "")
	if status != http.StatusConflict || !strings.Contains(out, "delivery_replayed") || len(w.received(t)) != 1 {
		t.Fatalf("replay: %d %s", status, out)
	}
	// A new delivery of an issue is another event; one of an event the hub doesn't record is acknowledged and ignored.
	issue, _ := json.Marshal(map[string]any{"action": "opened", "issue": map[string]any{"number": 7, "title": "Crash", "state": "open"}, "repository": map[string]any{"full_name": "acme/web-app"}})
	if status, _ := w.deliver(t, "issues", "delivery-2", issue, testWebhookSecret, ""); status != http.StatusAccepted || len(w.received(t)) != 2 {
		t.Fatalf("issue delivery: %d, %d events", status, len(w.received(t)))
	}
	if status, _ := w.deliver(t, "push", "delivery-3", []byte(`{"ref":"refs/heads/main"}`), testWebhookSecret, ""); status != http.StatusAccepted || len(w.received(t)) != 2 {
		t.Fatalf("push delivery: %d, %d events", status, len(w.received(t)))
	}
	if status, _ := w.deliver(t, "ping", "delivery-4", []byte(`{"zen":"Keep it logically awesome."}`), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("ping: %d", status)
	}
}

func TestAnUnsignedOrBadlySignedDeliveryIsRefusedAndRecordsNothing(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connect(t)
	body := prBody("Fix the login")
	otherBody := prBody("Fix the logout")
	cases := map[string]struct{ secret, sig string }{
		"another secret":              {secret: "another-webhook-secret-9876543210"},
		"a signature of another body": {sig: signBody([]byte(testWebhookSecret), otherBody)},
		"no prefix":                   {sig: strings.TrimPrefix(signBody([]byte(testWebhookSecret), body), "sha256=")},
		"not hex":                     {sig: "sha256=zz"},
		"an old sha1 header":          {sig: "sha1=" + strings.Repeat("a", 40)},
	}
	for name, c := range cases {
		secret := c.secret
		if secret == "" {
			secret = testWebhookSecret
		}
		if status, out := w.deliver(t, "pull_request", "bad-"+name, body, secret, c.sig); status != http.StatusUnauthorized || !strings.Contains(out, "invalid_signature") {
			t.Errorf("%s: %d %s", name, status, out)
		}
	}
	if len(w.received(t)) != 0 || w.count(t, `SELECT count(*) FROM connection_deliveries`) != 0 {
		t.Fatal("a refused delivery was recorded")
	}
	// A refused delivery doesn't use up its id: the same id signed properly works.
	if status, _ := w.deliver(t, "pull_request", "bad-another secret", body, testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("the genuine delivery after a forged one: %d", status)
	}
}

func TestATextWithASecretInADeliveryIsWithheld(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connect(t)
	fakeKey := "AKIA" + "Q3MZ7TBLKX4NR2WH" // AWS's documented shape, assembled so no scanner takes the source for a credential
	if status, out := w.deliver(t, "pull_request", "d-secret", prBody("rotate "+fakeKey+" today"), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("delivery with a secret in the title: %d %s", status, out)
	}
	got := w.received(t)
	if len(got) != 1 || got[0]["title"] != "" || fmt.Sprint(got[0]["withheld"]) != "[title]" || got[0]["number"] != float64(812) {
		t.Fatalf("recorded %v", got)
	}
	if w.count(t, `SELECT count(*) FROM events WHERE payload::text LIKE '%'||$1||'%'`, fakeKey) != 0 {
		t.Fatal("the secret was stored")
	}
}

func TestTheWebhookBodyIsLimited(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connect(t)
	big := bytes.Repeat([]byte("x"), connectionsapp.MaxWebhookBody+1)
	if status, out := w.deliver(t, "pull_request", "d-big", big, testWebhookSecret, ""); status != http.StatusUnprocessableEntity || !strings.Contains(out, "webhook_too_large") {
		t.Fatalf("an oversized delivery: %d %s", status, out)
	}
}

func TestRevokingAConnectionErasesItsSecretsAndSilencesTheWebhook(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newConnectionsWorld(t, true)
	c := w.connect(t)
	if w.count(t, `SELECT count(*) FROM connection_secrets WHERE connection_id = $1`, c.Id) != 2 {
		t.Fatal("secrets are stored")
	}
	r, _ := w.anna.RevokeConnectionWithResponse(ctx, c.Id, &client.RevokeConnectionParams{IdempotencyKey: key()})
	if r.JSON200 == nil || r.JSON200.Status != "revoked" || r.JSON200.RevokedAt == nil || r.JSON200.RevokedBy == nil {
		t.Fatalf("revoke: %d %s", r.StatusCode(), r.Body)
	}
	if w.count(t, `SELECT count(*) FROM connection_secrets`) != 0 {
		t.Fatal("revoking must erase the secrets, not flag them")
	}
	if status, _ := w.deliver(t, "pull_request", "after-revoke", prBody("x"), testWebhookSecret, ""); status != http.StatusNotFound {
		t.Fatalf("webhook after revoking: %d", status)
	}
	// Revoking again changes nothing; and a new connection can be set up, with new secrets.
	if again, _ := w.anna.RevokeConnectionWithResponse(ctx, c.Id, &client.RevokeConnectionParams{IdempotencyKey: key()}); again.JSON200 == nil {
		t.Fatalf("revoking twice: %d %s", again.StatusCode(), again.Body)
	}
	if w.count(t, `SELECT count(*) FROM events WHERE type = 'connection.revoked'`) != 1 {
		t.Fatal("a second revoke recorded an event")
	}
	second := w.connect(t)
	if second.Id == c.Id || w.count(t, `SELECT count(*) FROM connection_secrets WHERE connection_id = $1`, second.Id) != 2 {
		t.Fatal("setting up again")
	}
	if r, _ := w.anna.RevokeConnectionWithResponse(ctx, "con_nope", &client.RevokeConnectionParams{IdempotencyKey: key()}); r.StatusCode() != http.StatusNotFound {
		t.Fatalf("revoking an unknown connection: %d", r.StatusCode())
	}
}

func TestTheSecretsSurviveARebuildOfTheReadModels(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newConnectionsWorld(t, true)
	c := w.connect(t)
	if r, err := w.anna.RebuildProjectionsWithResponse(ctx, &client.RebuildProjectionsParams{IdempotencyKey: key()}, client.RebuildProjectionsRequest{Projection: "all"}); err != nil || r.JSON200 == nil {
		t.Fatalf("rebuild: %v %d %s", err, r.StatusCode(), r.Body)
	}
	got, _ := w.anna.GetConnectionWithResponse(ctx, c.Id)
	if got.JSON200 == nil || got.JSON200.Status != "active" {
		t.Fatalf("after a rebuild: %d %s", got.StatusCode(), got.Body)
	}
	if status, out := w.deliver(t, "pull_request", "after-rebuild", prBody("x"), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("a delivery after a rebuild: %d %s", status, out)
	}
}

func hmacSHA256(secret, body []byte) []byte {
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	return mac.Sum(nil)
}

func TestARetriedSetUpReplaysTheFirstAndLeavesNoSecondSetOfSecrets(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	w := newConnectionsWorld(t, true)
	k := key()
	create := func() *client.CreateConnectionResponse {
		r, err := w.anna.CreateConnectionWithResponse(ctx, &client.CreateConnectionParams{IdempotencyKey: k}, client.CreateConnectionRequest{
			Kind: "github", AppId: ptr(int64(testAppID)), InstallationId: ptr(int64(testInstallationID)), PrivateKey: &w.github.pem, WebhookSecret: testWebhookSecret,
		})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	first := create()
	if first.JSON201 == nil {
		t.Fatalf("first: %d %s", first.StatusCode(), first.Body)
	}
	// The retry is refused by the pre-check (the connection exists) or replayed by the key; either way nothing is added.
	again := create()
	if again.StatusCode() == http.StatusCreated && again.JSON201.Id != first.JSON201.Id {
		t.Fatalf("a retry made a second connection: %s", again.Body)
	}
	if w.count(t, `SELECT count(*) FROM connection_secrets`) != 2 || w.count(t, `SELECT count(*) FROM connections`) != 1 {
		t.Fatal("a retry left secrets or connections behind")
	}
}

func TestADeliveryIsNotOnAnyonesEventStream(t *testing.T) {
	t.Parallel()
	w := newConnectionsWorld(t, true)
	w.connect(t)
	createChannel(t, w.anna, "dev")
	streams := map[string]<-chan client.Event{}
	for name, c := range map[string]*client.ClientWithResponses{"admin": w.anna, "member": w.bob, "agent": w.annasAgent} {
		streams[name] = follow(t, c, bootstrapSeq(t, c))
	}
	if status, out := w.deliver(t, "pull_request", "delivery-1", prBody("Fix the login"), testWebhookSecret, ""); status != http.StatusAccepted {
		t.Fatalf("delivery: %d %s", status, out)
	}
	post(t, w.anna, "dev", "after the delivery")
	for name, s := range streams {
		if e := next(t, s); e.Type != "message.posted" {
			t.Fatalf("%s's stream got %s, want only the message", name, e.Type)
		}
	}
	// The log and the projector still have it.
	if len(w.received(t)) != 1 || w.count(t, `SELECT count(*) FROM connection_deliveries WHERE delivery_id = 'delivery-1'`) != 1 {
		t.Fatal("the delivery is in the log and the projection")
	}
}

// filesPage is one page of a JSON array of files, as GitHub pages them.
// commitPathRE is the path of one commit (not of its check suites or runs).
var commitPathRE = regexp.MustCompile(`^/repos/[^/]+/[^/]+/commits/[^/]+$`)

// commitPage is a page of a commit: the commit as it is, with the part of its files that page holds.
func commitPage(all, page, perPage string) string {
	var commit map[string]json.RawMessage
	if json.Unmarshal([]byte(all), &commit) != nil {
		return all
	}
	files, ok := commit["files"]
	if !ok {
		return all
	}
	commit["files"] = json.RawMessage(filesPage(string(files), page, perPage))
	out, _ := json.Marshal(commit)
	return string(out)
}

func filesPage(all, page, perPage string) string {
	var files []json.RawMessage
	if json.Unmarshal([]byte(all), &files) != nil {
		return all
	}
	p, _ := strconv.Atoi(page)
	n, _ := strconv.Atoi(perPage)
	if p < 1 || n < 1 {
		return all
	}
	from := min((p-1)*n, len(files))
	out, _ := json.Marshal(files[from:min(from+n, len(files))])
	return string(out)
}
