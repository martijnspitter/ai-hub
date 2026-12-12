package cli

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretbox"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// acceptingGitHub stands in for GitHub's API: it issues an installation token to anyone (the server tests check the real App
// authentication against a fake that verifies the JWT).
func acceptingGitHub(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"token":"fake-installation-token","expires_at":"2030-01-01T00:00:00Z"}`)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

const (
	fakeSecret = "example-webhook-secret-0123456789"
)

func TestAdminConnectionsSetUpAndRevokeWithSecretsFromFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	setenv(t, "HUB_CONFIG_DIR", dir)
	key, err := secretbox.Generate("k1")
	if err != nil {
		t.Fatal(err)
	}
	github := acceptingGitHub(t)
	server := startHubOptions(t, func(c *config.Config) { c.Secrets.MasterKey, c.Secrets.GitHubAPIURL = secretbox.Format(key), github })
	setenv(t, "HUB_SERVER", server)
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, out, _ := run(t, "admin", "connections", "list"); code != ExitOK || !strings.Contains(out, "No connections") {
		t.Fatalf("list without connections: %d %q", code, out)
	}
	keyFile, secretFile := filepath.Join(dir, "app.pem"), filepath.Join(dir, "secret.txt")
	if err := os.WriteFile(keyFile, generatedPEM(t), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(secretFile, []byte(fakeSecret+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	create := []string{"admin", "connections", "create", "github", "--app-id", "123456", "--installation-id", "7890123", "--private-key-file", keyFile, "--webhook-secret-file", secretFile}

	// Owner-only: confirmed on a terminal, which agents' shells aren't.
	if code, _, errOut := run(t, create...); code != ExitForbidden || !strings.Contains(errOut, "owner-only") {
		t.Fatalf("create without a terminal: %d %q", code, errOut)
	}
	// The secrets are never arguments: a flag that carries one doesn't exist.
	if code, _, _ := run(t, append(create, "--webhook-secret", fakeSecret)...); code != ExitUsage {
		t.Fatalf("a secret as a flag must be refused, got %d", code)
	}
	if code, _, errOut := run(t, "admin", "connections", "create", "github", "--app-id", "1", "--installation-id", "2", "--private-key-file", "-", "--webhook-secret-file", "-"); code != ExitUsage || !strings.Contains(errOut, "only one") {
		t.Fatalf("both from stdin: %d %q", code, errOut)
	}

	code, out, errOut := runAtTerminal(t, "yes\n", create...)
	if code != ExitOK || !strings.Contains(out, "connected") || !strings.Contains(out, "con_") {
		t.Fatalf("create: %d %q %q", code, out, errOut)
	}
	if strings.Contains(out+errOut, fakeSecret) || strings.Contains(out+errOut, "PRIVATE KEY") {
		t.Fatalf("a secret was printed: %q %q", out, errOut)
	}
	at := strings.Index(out, "con_")
	if at < 0 {
		t.Fatalf("no connection id in %q", out)
	}
	id := strings.Fields(out[at:])[0]

	if code, out, _ := run(t, "admin", "connections", "list"); code != ExitOK || !strings.Contains(out, id) || !strings.Contains(out, "active") {
		t.Fatalf("list: %d %q", code, out)
	}
	if code, out, _ := run(t, "admin", "connections", "get", id, "--json"); code != ExitOK || !strings.Contains(out, `"status":"active"`) || !strings.Contains(out, `"last_delivery_at":null`) {
		t.Fatalf("get: %d %q", code, out)
	}
	// Connection health (#651): nothing arrived yet; a delivery with another secret is refused and says so; a verified one is live.
	if code, out, _ := run(t, "admin", "connections", "get", id); code != ExitOK || !strings.Contains(out, "webhook: no live events yet") {
		t.Fatalf("get before any delivery: %d %q", code, out)
	}
	deliver(t, server, "another-webhook-secret-0123456789")
	if code, out, _ := run(t, "admin", "connections", "get", id); code != ExitOK || !strings.Contains(out, "webhook: deliveries refused: wrong signature") || !strings.Contains(out, "must be the one the hub holds") {
		t.Fatalf("get after a refused delivery: %d %q", code, out)
	}
	deliver(t, server, fakeSecret)
	if code, out, _ := run(t, "admin", "connections", "list"); code != ExitOK || !strings.Contains(out, "WEBHOOK") || !strings.Contains(out, "live events") {
		t.Fatalf("list after a verified delivery: %d %q", code, out)
	}
	// The webhook secret can come from stdin after the confirmation: revoke first, then set up again that way.
	if code, out, errOut := runAtTerminal(t, "yes\n", "admin", "connections", "revoke", id); code != ExitOK || !strings.Contains(out, "revoked") {
		t.Fatalf("revoke: %d %q %q", code, out, errOut)
	}
	again := []string{"admin", "connections", "create", "github", "--app-id", "123456", "--installation-id", "7890123", "--private-key-file", keyFile, "--webhook-secret-file", "-"}
	if code, out, errOut := runAtTerminal(t, "yes\n"+fakeSecret+"\n", again...); code != ExitOK || !strings.Contains(out, "connected") {
		t.Fatalf("create with the secret on stdin: %d %q %q", code, out, errOut)
	}
}

// deliver posts GitHub's ping to the hub's webhook, signed with secret.
func deliver(t *testing.T, server, secret string) {
	t.Helper()
	body := []byte(`{"zen":"Keep it logically awesome."}`)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, server+"/v1/webhooks/github", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-GitHub-Event", "ping")
	req.Header.Set("X-GitHub-Delivery", fmt.Sprintf("ping-%d", time.Now().UnixNano()))
	req.Header.Set("X-Hub-Signature-256", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
}

// The cases of the webhook line, the same as the web mapper's (connections.mapper.test.ts, "the webhook line"): keep the
// two tables in step. A refusal says "refused" only when no verified delivery came after it and the last verified one is
// an hour old or more (#691): a stray delivery with a wrong signature, while verified ones keep arriving, is a note.
func TestTheWebhookLineHasFourStates(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	at := func(d time.Duration) *time.Time { ts := now.Add(-d); return &ts }
	reason := func(r string) *string { return &r }
	wrong := reason("invalid_signature")
	cases := []struct {
		name  string
		c     client.Connection
		long  string
		short string
	}{
		{"nothing yet", client.Connection{Status: "active", Kind: "github"}, "no live events yet. GitHub sends one", "no live events yet"},
		{"live", client.Connection{Status: "active", LastDeliveryAt: at(time.Hour)}, "live events (last ", "live events"},
		{"quiet", client.Connection{Status: "active", Kind: "linear", LastDeliveryAt: at(48 * time.Hour)}, "no live events since ", "no live events since "},
		{"never verified, refused", client.Connection{Status: "active", Kind: "linear", LastRejectedAt: at(time.Minute), LastRejectedReason: wrong}, "deliveries refused: wrong signature", "refused: wrong signature"},
		{"refused, none since, the last verified an hour old or more", client.Connection{Status: "active", LastDeliveryAt: at(2 * time.Hour), LastRejectedAt: at(time.Minute), LastRejectedReason: wrong}, "deliveries refused: wrong signature", "refused: wrong signature"},
		{"refused, none since, the last verified recent", client.Connection{Status: "active", LastDeliveryAt: at(10 * time.Minute), LastRejectedAt: at(time.Minute), LastRejectedReason: wrong}, "live events (last ", "live events (one refused "},
		{"a stray refusal between verified deliveries", client.Connection{Status: "active", LastDeliveryAt: at(time.Minute), LastRejectedAt: at(time.Hour), LastRejectedReason: wrong}, "A delivery with a wrong signature was refused on ", "live events (one refused "},
		{"a refusal more than a day ago", client.Connection{Status: "active", LastDeliveryAt: at(time.Minute), LastRejectedAt: at(48 * time.Hour), LastRejectedReason: wrong}, "live events (last ", "live events"},
		{"a clock that is off", client.Connection{Status: "active", Kind: "linear", LastRejectedAt: at(time.Minute), LastRejectedReason: reason("stale_delivery")}, "Check the hub's clock", "refused: time off by more than a minute"},
	}
	for _, c := range cases {
		if got := webhookLong(c.c, now); !strings.Contains(got, c.long) {
			t.Errorf("%s: get says %q, want %q", c.name, got, c.long)
		}
		if got := webhookShort(c.c, now); !strings.HasPrefix(got, c.short) {
			t.Errorf("%s: list says %q, want %q", c.name, got, c.short)
		}
	}
	if got := webhookLong(cases[7].c, now); strings.Contains(got, "refused") {
		t.Errorf("a refusal more than a day ago leaves no note: %q", got)
	}
	if got := webhookShort(cases[7].c, now); got != "live events" {
		t.Errorf("a refusal more than a day ago leaves no note in the list: %q", got)
	}
	if got := webhookShort(client.Connection{Status: "revoked", LastDeliveryAt: at(time.Minute)}, now); got != "-" {
		t.Errorf("a revoked connection has no webhook line: %q", got)
	}
}

func TestAdminConnectionsAreRefusedToAgents(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	setenv(t, "HUB_TOKEN", mintAgentToken(t))
	for _, args := range [][]string{{"admin", "connections", "list"}, {"admin", "connections", "get", "con_x"}} {
		if code, _, errOut := run(t, args...); code != ExitForbidden || !strings.Contains(errOut, "person_only") {
			t.Fatalf("%v with an agent token: %d %q", args, code, errOut)
		}
	}
}

// generatedPEM is a fresh private key in the form GitHub issues it.
func generatedPEM(t *testing.T) []byte {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)})
}
