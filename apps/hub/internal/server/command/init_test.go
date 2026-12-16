package command

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/modules/identity/google/googletest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/config"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/exitcode"
)

// Fake values only: none of them may look like a real credential (AGENTS.md rule 8), and none may show up in what
// hub-server init prints. Failure messages name the settings that differ, never their values.
const (
	initWebSecret    = "test-web-client-secret"
	initDeviceSecret = "test-device-client-secret"
	initDBPassword   = "test-db-password"
	initDatabaseURL  = "postgres://hub:" + initDBPassword + "@db.internal:5432/hub?sslmode=require"
)

// initAnswers are a person's answers to hub-server init, one per line.
func initAnswers(lines ...string) string { return strings.Join(lines, "\n") + "\n" }

var validInitAnswers = []string{
	"https://hub.acme.test", // public URL
	"",                      // listen address: the default
	"web-client-id.apps.example.test",
	initWebSecret,
	"device-client-id.apps.example.test",
	initDeviceSecret,
	"acme.test",       // allowed domains
	"anna@other.test", // allowed emails
	initDatabaseURL,   // database URL
	"",                // data directory: the default
	"n",               // don't check a running hub now
}

// runInit runs hub-server init at a fake terminal (stdin answers, stderr prompts) with sys.
func runInit(t *testing.T, sys system, answers string, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := runWith(context.Background(), sys, append([]string{"init"}, args...), strings.NewReader(answers), &out, &errOut)
	return code, out.String(), errOut.String()
}

func assertNoSecrets(t *testing.T, where, text string) {
	t.Helper()
	for _, secret := range []string{initWebSecret, initDeviceSecret, initDBPassword} {
		if strings.Contains(text, secret) {
			t.Errorf("%s shows a secret back", where)
		}
	}
}

// readEnvFile parses KEY=value lines the way a shell would for the values hub-server init writes.
func readEnvFile(t *testing.T, path string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	env := map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, _ := strings.Cut(line, "=")
		if strings.HasPrefix(value, "'") {
			value = strings.ReplaceAll(strings.TrimSuffix(strings.TrimPrefix(value, "'"), "'"), `'\''`, "'")
		}
		env[key] = value
	}
	return env
}

func TestHubInitWritesTheServerConfigurationReadableOnlyByItsOwner(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HUB_CONFIG_DIR", dir)
	code, out, errOut := runInit(t, testSystem(true), initAnswers(validInitAnswers...))
	if code != exitcode.OK {
		t.Fatalf("hub-server init: %d %q", code, errOut)
	}
	assertNoSecrets(t, "stdout", out)
	assertNoSecrets(t, "stderr", errOut)
	for _, want := range []string{
		"https://hub.acme.test/v1/auth/google/callback", // the exact redirect URI to register
		"TVs and Limited Input devices",
		"HUB_GOOGLE_CLIENT_SECRET=(set, hidden)",
		"HUB_DATABASE_URL=postgres://hub@db.internal:5432/hub (password and options hidden)",
		"hub-server init --check --server https://hub.acme.test",
	} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr misses %q:\n%s", want, errOut)
		}
	}

	path := filepath.Join(dir, "hub.env")
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("hub.env: %v %v", err, info)
	}
	env := readEnvFile(t, path)
	want := map[string]string{
		"HUB_PUBLIC_URL": "https://hub.acme.test", "HUB_HTTP_ADDR": "127.0.0.1:8080", "HUB_DATABASE_URL": initDatabaseURL,
		"HUB_GOOGLE_CLIENT_ID": "web-client-id.apps.example.test", "HUB_GOOGLE_CLIENT_SECRET": initWebSecret,
		"HUB_GOOGLE_DEVICE_CLIENT_ID": "device-client-id.apps.example.test", "HUB_GOOGLE_DEVICE_CLIENT_SECRET": initDeviceSecret,
		"HUB_ALLOWED_DOMAINS": "acme.test", "HUB_ALLOWED_EMAILS": "anna@other.test", "HUB_DATA_DIR": "/var/lib/ai-hub",
	}
	for k, v := range want {
		if env[k] != v {
			t.Errorf("hub.env: %s isn't what was answered", k)
		}
	}
	// A fresh Web Push key pair is generated (#104): the private one is never shown, and the pair matches.
	if env["HUB_VAPID_PUBLIC_KEY"] == "" || env["HUB_VAPID_PRIVATE_KEY"] == "" || strings.Contains(out+errOut, env["HUB_VAPID_PRIVATE_KEY"]) {
		t.Errorf("VAPID keys: public %q, private set %v, or the private key was shown", env["HUB_VAPID_PUBLIC_KEY"], env["HUB_VAPID_PRIVATE_KEY"] != "")
	}
	if err := config.ValidateVAPID(env["HUB_VAPID_PUBLIC_KEY"], env["HUB_VAPID_PRIVATE_KEY"]); err != nil {
		t.Errorf("generated VAPID keys: %v", err)
	}
	if !strings.Contains(errOut, "HUB_VAPID_PRIVATE_KEY=(set, hidden)") {
		t.Errorf("stderr should list the private key as hidden:\n%s", errOut)
	}
	// A master key for the connections' secrets is generated (ADR-0037): the server reads it, and it is never shown.
	if env["HUB_MASTER_KEY"] == "" || strings.Contains(out+errOut, env["HUB_MASTER_KEY"]) || !strings.Contains(errOut, "HUB_MASTER_KEY=(set, hidden)") {
		t.Errorf("master key: set %v, or it was shown:\n%s", env["HUB_MASTER_KEY"] != "", errOut)
	}
	// The server accepts it as it is.
	cfg, err := config.Load(config.LoadOptions{LookupEnv: func(k string) (string, bool) { v, ok := env[k]; return v, ok }})
	if err != nil {
		t.Fatalf("the server refuses the written configuration: %v", err)
	}
	if keys, err := cfg.Secrets.Keys(); err != nil || len(keys) != 1 || keys[0].ID != "k1" {
		t.Errorf("the written master key: %v, %v", keys, err)
	}

	// Running it again asks before replacing the file, and keeps it on no.
	before, _ := os.ReadFile(path)
	code, _, errOut = runInit(t, testSystem(true), initAnswers("n"))
	after, _ := os.ReadFile(path)
	if code != exitcode.Error || !strings.Contains(errOut, "exists. Replace it?") || !bytes.Equal(before, after) {
		t.Fatalf("hub-server init over an existing file: %d %q", code, errOut)
	}
}

func TestHubInitAsksAgainUntilTheAnswersWork(t *testing.T) {
	dir := t.TempDir()
	answers := append([]string{
		"hub.acme.test",             // not a URL
		"http://hub.acme.test",      // not https
		"https://hub.acme.test/hub", // a path
	}, validInitAnswers[:6]...)
	answers = append(answers,
		"", "", // no allow-list
		"acme.test", "", // a domain
		"mysql://db.internal/hub", // not Postgres
		initDatabaseURL,
		"data/relative", "", // not absolute, then the default
		"n",
	)
	code, _, errOut := runInit(t, testSystem(true), initAnswers(answers...), "--out", filepath.Join(dir, "team.env"))
	if code != exitcode.OK {
		t.Fatalf("hub-server init: %d %q", code, errOut)
	}
	for _, want := range []string{"not an absolute URL", "needs https", "without a path", "an allow-list is required", "not a Postgres URL", "an absolute path"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr misses %q", want)
		}
	}
	if env := readEnvFile(t, filepath.Join(dir, "team.env")); env["HUB_PUBLIC_URL"] != "https://hub.acme.test" || env["HUB_ALLOWED_EMAILS"] != "" {
		t.Fatalf("team.env: public URL %q, allowed emails %q", env["HUB_PUBLIC_URL"], env["HUB_ALLOWED_EMAILS"])
	}

	// Ctrl-D stops without writing anything.
	code, _, errOut = runInit(t, testSystem(true), "https://hub.acme.test\n", "--out", filepath.Join(dir, "other.env"))
	if _, err := os.Stat(filepath.Join(dir, "other.env")); code != exitcode.Error || !strings.Contains(errOut, "nothing written") || err == nil {
		t.Fatalf("cancelled: %d %q %v", code, errOut, err)
	}
}

func TestHubInitReadsSecretsWithoutEcho(t *testing.T) {
	sys := testSystem(true)
	var hidden []string
	secrets := []string{initWebSecret, initDeviceSecret, initDatabaseURL}
	sys.readSecret = func(stdin io.Reader) (string, error) {
		s := secrets[len(hidden)]
		hidden = append(hidden, s)
		return s, nil
	}
	// The terminal answers everything else; the secrets come from the no-echo reader.
	answers := initAnswers("https://hub.acme.test", "", "web-client-id.apps.example.test",
		"device-client-id.apps.example.test", "acme.test", "", "", "n")
	path := filepath.Join(t.TempDir(), "hub.env")
	code, out, errOut := runInit(t, sys, answers, "--out", path)
	if code != exitcode.OK || len(hidden) != 3 {
		t.Fatalf("hub-server init: %d %q, read without echo: %d", code, errOut, len(hidden))
	}
	assertNoSecrets(t, "stdout", out)
	assertNoSecrets(t, "stderr", errOut)
	if env := readEnvFile(t, path); env["HUB_GOOGLE_DEVICE_CLIENT_SECRET"] != initDeviceSecret {
		t.Fatal("hub.env: the device client secret isn't the one read without echo")
	}
}

func TestHubInitPrintsAKubernetesSecret(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HUB_CONFIG_DIR", dir)
	answers := append([]string{}, validInitAnswers...)
	answers[1] = "" // a container listens on 0.0.0.0:8080 by default
	code, out, errOut := runInit(t, testSystem(true), initAnswers(answers...), "--kubernetes-secret", "ai-hub")
	if code != exitcode.OK {
		t.Fatalf("hub-server init --kubernetes-secret: %d %q", code, errOut)
	}
	assertNoSecrets(t, "stderr", errOut)
	var secret struct {
		APIVersion string            `yaml:"apiVersion"`
		Kind       string            `yaml:"kind"`
		Metadata   map[string]string `yaml:"metadata"`
		StringData map[string]string `yaml:"stringData"`
	}
	if err := yaml.Unmarshal([]byte(out), &secret); err != nil {
		t.Fatalf("stdout isn't YAML: %v", err)
	}
	if secret.Kind != "Secret" || secret.APIVersion != "v1" || secret.Metadata["name"] != "ai-hub" ||
		secret.StringData["HUB_DATABASE_URL"] != initDatabaseURL || secret.StringData["HUB_HTTP_ADDR"] != "0.0.0.0:8080" ||
		secret.StringData["HUB_GOOGLE_CLIENT_SECRET"] != initWebSecret {
		t.Fatalf("secret: %s %s %v, settings %d", secret.APIVersion, secret.Kind, secret.Metadata, len(secret.StringData))
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("hub-server init --kubernetes-secret wrote files: %v", entries)
	}

	// Never onto a terminal, where everyone behind the screen reads it.
	sys := testSystem(true)
	sys.outputIsTerminal = func(io.Writer) bool { return true }
	code, out, errOut = runInit(t, sys, initAnswers(validInitAnswers...), "--kubernetes-secret", "ai-hub")
	if code != exitcode.Usage || out != "" || !strings.Contains(errOut, "> hub-secret.yaml") {
		t.Fatalf("to a terminal: %d, %d bytes on stdout, %q", code, len(out), errOut)
	}
}

func TestHubInitRefusesWhatWouldLeakTheConfiguration(t *testing.T) {
	// Not at a terminal: hub-server init is for a person.
	code, _, errOut := runInit(t, testSystem(false), initAnswers(validInitAnswers...), "--out", filepath.Join(t.TempDir(), "hub.env"))
	if code != exitcode.Usage || !strings.Contains(errOut, "terminal") {
		t.Fatalf("without a terminal: %d %q", code, errOut)
	}
	// Never into a git repository.
	repo := t.TempDir()
	if err := os.Mkdir(filepath.Join(repo, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(repo, "deploy", "hub.env")
	code, _, errOut = runInit(t, testSystem(true), initAnswers(validInitAnswers...), "--out", path)
	if _, err := os.Stat(path); code != exitcode.Usage || !strings.Contains(errOut, "inside the git repository") || err == nil {
		t.Fatalf("into a repository: %d %q %v", code, errOut, err)
	}
}

func TestHubInitCheckTellsWhetherAHubIsReadyForATeam(t *testing.T) {
	t.Setenv("HUB_CONFIG_DIR", t.TempDir())
	hosted := startGoogleHub(t, googletest.New(t))
	code, out, errOut := run(t, "init", "--check", "--server", hosted)
	if code != exitcode.OK || !strings.Contains(out, "✓ ready (/readyz)") || !strings.Contains(out, "✓ production mode") ||
		!strings.Contains(out, "✓ Google sign-in") {
		t.Fatalf("hosted hub: %d %q %q", code, out, errOut)
	}

	dev := startHub(t)
	code, out, _ = run(t, "init", "--check", "--server", dev, "--json")
	if code != exitcode.Config || !strings.Contains(out, `"dev":true`) || !strings.Contains(out, `"login_providers":["dev"]`) ||
		!strings.Contains(out, `"ok":false`) {
		t.Fatalf("dev hub: %d %q", code, out)
	}

	if code, _, errOut = run(t, "init", "--check", "--server", "http://127.0.0.1:1"); code != exitcode.Unavailable {
		t.Fatalf("no hub: %d %q", code, errOut)
	}
}
