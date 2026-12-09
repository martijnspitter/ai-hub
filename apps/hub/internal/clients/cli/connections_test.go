package cli

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server"
	connectionsapp "github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/connections/app"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretbox"
)

// acceptingGitHub stands in for GitHub: the server tests check the real App authentication against a fake GitHub.
type acceptingGitHub struct{}

func (acceptingGitHub) Verify(context.Context, connectionsapp.GitHubCredentials) error { return nil }
func (acceptingGitHub) InstallationToken(context.Context, connectionsapp.GitHubCredentials) (connectionsapp.InstallationToken, error) {
	return connectionsapp.InstallationToken{Token: "fake"}, nil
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
	setenv(t, "HUB_SERVER", startHubOptions(t, func(c *config.Config) { c.Secrets.MasterKey = secretbox.Format(key) }, server.WithGitHubAuth(acceptingGitHub{})))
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
	id := strings.Fields(strings.TrimPrefix(out[strings.Index(out, "con_"):], ""))[0]

	if code, out, _ := run(t, "admin", "connections", "list"); code != ExitOK || !strings.Contains(out, id) || !strings.Contains(out, "active") {
		t.Fatalf("list: %d %q", code, out)
	}
	if code, out, _ := run(t, "admin", "connections", "get", id, "--json"); code != ExitOK || !strings.Contains(out, `"status":"active"`) {
		t.Fatalf("get: %d %q", code, out)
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
