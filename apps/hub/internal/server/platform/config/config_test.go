package config

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretbox"
)

// env looks keys up in m; HUB_DATA_DIR is set to a valid directory unless the test says otherwise (even to "").
func env(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) {
		v, ok := m[k]
		if !ok && k == "HUB_DATA_DIR" {
			return "/var/lib/ai-hub", true
		}
		return v, ok
	}
}

func ptr[T any](v T) *T { return &v }

func TestDevDefaults(t *testing.T) {
	cfg, err := Load(LoadOptions{
		LookupEnv: env(map[string]string{"HUB_DATABASE_URL": "postgres://x"}),
		Overrides: Overrides{Dev: ptr(true)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Log.Format != "text" {
		t.Errorf("dev log format = %q, want text", cfg.Log.Format)
	}
	if cfg.HTTP.PublicURL != "http://127.0.0.1:8080" {
		t.Errorf("dev public url = %q", cfg.HTTP.PublicURL)
	}
}

func TestPrecedenceFileEnvFlags(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "hub.yaml")
	content := "dev: true\nhttp:\n  addr: 127.0.0.1:1111\ndatabase:\n  url: postgres://file\nlog:\n  level: debug\n"
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(LoadOptions{
		File:      file,
		LookupEnv: env(map[string]string{"HUB_HTTP_ADDR": "127.0.0.1:2222", "HUB_DATABASE_URL": "postgres://env"}),
		Overrides: Overrides{Addr: ptr("127.0.0.1:3333")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTP.Addr != "127.0.0.1:3333" {
		t.Errorf("flag should win: addr = %q", cfg.HTTP.Addr)
	}
	if cfg.Database.URL != "postgres://env" {
		t.Errorf("env should beat file: url = %q", cfg.Database.URL)
	}
	if cfg.Log.Level != "debug" || !cfg.Dev {
		t.Errorf("file values should apply: %+v", cfg)
	}
}

// The hub no longer limits sub-agents (#770): the old variable and file key still load, change nothing and say so.
func TestTheOldSubAgentLimitIsIgnoredWithAWarning(t *testing.T) {
	base := map[string]string{"HUB_DATABASE_URL": "postgres://x"}
	cfg, err := Load(LoadOptions{LookupEnv: env(base), Overrides: Overrides{Dev: ptr(true)}})
	if err != nil || len(cfg.Warnings) != 0 {
		t.Fatalf("no setting: err=%v warnings=%v", err, cfg.Warnings)
	}
	for _, v := range []string{"2", "64", "many"} { // whatever it says, it isn't validated or used
		cfg, err = Load(LoadOptions{LookupEnv: env(map[string]string{"HUB_DATABASE_URL": "postgres://x", "HUB_MAX_SUB_AGENTS": v}), Overrides: Overrides{Dev: ptr(true)}})
		if err != nil {
			t.Fatalf("HUB_MAX_SUB_AGENTS=%s refused: %v", v, err)
		}
		if len(cfg.Warnings) != 1 || !strings.Contains(cfg.Warnings[0], "HUB_MAX_SUB_AGENTS is ignored") {
			t.Errorf("HUB_MAX_SUB_AGENTS=%s warnings = %v", v, cfg.Warnings)
		}
	}
	file := filepath.Join(t.TempDir(), "hub.yaml")
	if err = os.WriteFile(file, []byte("dev: true\nlimits:\n  max_sub_agents: 2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load(LoadOptions{File: file, LookupEnv: env(base)})
	if err != nil || len(cfg.Warnings) != 1 || !strings.Contains(cfg.Warnings[0], "limits.max_sub_agents") {
		t.Errorf("file key: err=%v warnings=%v", err, cfg.Warnings)
	}
}

func TestUnknownFileKeyIsRejected(t *testing.T) {
	file := filepath.Join(t.TempDir(), "hub.yaml")
	if err := os.WriteFile(file, []byte("databse:\n  url: x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(LoadOptions{File: file, LookupEnv: env(nil)}); err == nil {
		t.Fatal("expected error for unknown key")
	}
}

// google is a valid Google sign-in setup with an allow-list, added to the env of non-dev cases.
var google = map[string]string{
	"HUB_GOOGLE_CLIENT_ID": "web-client.example", "HUB_GOOGLE_CLIENT_SECRET": "not-a-real-secret", "HUB_ALLOWED_DOMAINS": "acme.test",
}

func with(env map[string]string, extra map[string]string) map[string]string {
	out := map[string]string{}
	for _, m := range []map[string]string{env, extra} {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

func TestValidation(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		dev     bool
		wantErr string
	}{
		{"missing database", map[string]string{}, true, "database.url is required"},
		{"dev on all interfaces", map[string]string{"HUB_DATABASE_URL": "x", "HUB_HTTP_ADDR": "0.0.0.0:8080"}, true, "dev mode refuses"},
		{"dev non-local allowed", map[string]string{"HUB_DATABASE_URL": "x", "HUB_HTTP_ADDR": "0.0.0.0:8080", "HUB_DEV_ALLOW_NON_LOCAL": "true"}, true, ""},
		{"prod needs public url", map[string]string{"HUB_DATABASE_URL": "x"}, false, "public_url is required"},
		{"prod needs https", map[string]string{"HUB_DATABASE_URL": "x", "HUB_PUBLIC_URL": "http://hub.example.com"}, false, "must use https"},
		{"prod https ok", with(google, map[string]string{"HUB_DATABASE_URL": "x", "HUB_PUBLIC_URL": "https://hub.example.com"}), false, ""},
		{"prod localhost http ok", with(google, map[string]string{"HUB_DATABASE_URL": "x", "HUB_PUBLIC_URL": "http://localhost:8080"}), false, ""},
		{"prod needs a login provider", map[string]string{"HUB_DATABASE_URL": "x", "HUB_PUBLIC_URL": "https://hub.example.com", "HUB_ALLOWED_DOMAINS": "acme.test"}, false, "no login provider"},
		{"prod needs an allow-list", with(google, map[string]string{"HUB_DATABASE_URL": "x", "HUB_PUBLIC_URL": "https://hub.example.com", "HUB_ALLOWED_DOMAINS": ""}), false, "no allow-list"},
		{"prod with an email allow-list", with(google, map[string]string{"HUB_DATABASE_URL": "x", "HUB_PUBLIC_URL": "https://hub.example.com", "HUB_ALLOWED_DOMAINS": "", "HUB_ALLOWED_EMAILS": "anna@acme.test"}), false, ""},
		{"dev needs no provider or allow-list", map[string]string{"HUB_DATABASE_URL": "x"}, true, ""},
		{"google id without secret", map[string]string{"HUB_DATABASE_URL": "x", "HUB_GOOGLE_CLIENT_ID": "web-client.example"}, true, "HUB_GOOGLE_CLIENT_SECRET"},
		{"device id without secret", map[string]string{"HUB_DATABASE_URL": "x", "HUB_GOOGLE_DEVICE_CLIENT_ID": "device-client.example"}, true, "HUB_GOOGLE_DEVICE_CLIENT_SECRET"},
		{"bad allowed domain", map[string]string{"HUB_DATABASE_URL": "x", "HUB_ALLOWED_DOMAINS": "anna@acme.test"}, true, "is not a domain"},
		{"bad allowed email", map[string]string{"HUB_DATABASE_URL": "x", "HUB_ALLOWED_EMAILS": "anna"}, true, "is not an email"},
		{"bad log level", map[string]string{"HUB_DATABASE_URL": "x", "HUB_LOG_LEVEL": "loud"}, true, "log.level"},
		{"metrics listener ok", map[string]string{"HUB_DATABASE_URL": "x", "HUB_METRICS_ADDR": "127.0.0.1:9090"}, true, ""},
		{"metrics addr not host:port", map[string]string{"HUB_DATABASE_URL": "x", "HUB_METRICS_ADDR": "9090"}, true, "http.metrics_addr"},
		{"metrics on the public port", map[string]string{"HUB_DATABASE_URL": "x", "HUB_METRICS_ADDR": "127.0.0.1:8080"}, true, "must differ"},
		{"bad bool", map[string]string{"HUB_DATABASE_URL": "x", "HUB_DEV_ALLOW_NON_LOCAL": "yes please"}, true, "not a boolean"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Load(LoadOptions{LookupEnv: env(tc.env), Overrides: Overrides{Dev: ptr(tc.dev)}})
			switch {
			case tc.wantErr == "" && err != nil:
				t.Fatalf("unexpected error: %v", err)
			case tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)):
				t.Fatalf("error = %v, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}

func TestGoogleAndAllowListsFromEnv(t *testing.T) {
	cfg, err := Load(LoadOptions{LookupEnv: env(with(google, map[string]string{
		"HUB_DATABASE_URL":                "x",
		"HUB_PUBLIC_URL":                  "https://hub.example.com",
		"HUB_GOOGLE_DEVICE_CLIENT_ID":     "device-client.example",
		"HUB_GOOGLE_DEVICE_CLIENT_SECRET": "not-a-real-secret",
		"HUB_ALLOWED_DOMAINS":             " @Acme.test, example.org ",
		"HUB_ALLOWED_EMAILS":              "Anna@Other.test",
	}))})
	if err != nil {
		t.Fatal(err)
	}
	a := cfg.Auth
	if !a.Google.WebEnabled() || !a.Google.DeviceEnabled() || a.Google.Issuer != "" {
		t.Fatalf("google: %+v", a.Google)
	}
	if strings.Join(a.AllowedDomains, ",") != "acme.test,example.org" || strings.Join(a.AllowedEmails, ",") != "anna@other.test" {
		t.Fatalf("allow-lists: %q %q", a.AllowedDomains, a.AllowedEmails)
	}
}

func TestDevLoginDefaultsOffWhenGoogleIsConfigured(t *testing.T) {
	google := map[string]string{"HUB_DATABASE_URL": "x", "HUB_GOOGLE_CLIENT_ID": "id", "HUB_GOOGLE_CLIENT_SECRET": "s"}
	with := func(extra map[string]string) map[string]string {
		m := map[string]string{}
		for k, v := range google {
			m[k] = v
		}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	cases := []struct {
		name    string
		env     map[string]string
		dev     bool
		want    bool
		wantErr string
	}{
		{"dev without google", map[string]string{"HUB_DATABASE_URL": "x"}, true, true, ""},
		{"dev with google", google, true, false, ""},
		{"dev with google, forced on", with(map[string]string{"HUB_DEV_LOGIN": "true"}), true, true, ""},
		{"dev without google, forced off", map[string]string{"HUB_DATABASE_URL": "x", "HUB_DEV_LOGIN": "false"}, true, false, "no way to sign in"},
		{"not dev, forced on", with(map[string]string{"HUB_DEV_LOGIN": "true", "HUB_PUBLIC_URL": "https://hub.example.com", "HUB_ALLOWED_DOMAINS": "acme.test"}), false, false, "only works in dev mode"},
		{"bad value", with(map[string]string{"HUB_DEV_LOGIN": "sometimes"}), true, false, "not a boolean"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := Load(LoadOptions{LookupEnv: env(tc.env), Overrides: Overrides{Dev: ptr(tc.dev)}})
			switch {
			case tc.wantErr != "":
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want %q", err, tc.wantErr)
				}
			case err != nil:
				t.Fatal(err)
			case cfg.DevLoginEnabled() != tc.want:
				t.Fatalf("DevLoginEnabled() = %v, want %v", cfg.DevLoginEnabled(), tc.want)
			}
		})
	}
}

func TestMetricsListenerIsOffByDefault(t *testing.T) {
	cfg, err := Load(LoadOptions{LookupEnv: env(map[string]string{"HUB_DATABASE_URL": "x"}), Overrides: Overrides{Dev: ptr(true)}})
	if err != nil || cfg.HTTP.MetricsAddr != "" {
		t.Fatalf("metrics addr = %q, err %v", cfg.HTTP.MetricsAddr, err)
	}
	cfg, err = Load(LoadOptions{LookupEnv: env(map[string]string{"HUB_DATABASE_URL": "x", "HUB_METRICS_ADDR": "127.0.0.1:9090"}), Overrides: Overrides{Dev: ptr(true)}})
	if err != nil || cfg.HTTP.MetricsAddr != "127.0.0.1:9090" {
		t.Fatalf("metrics addr = %q, err %v", cfg.HTTP.MetricsAddr, err)
	}
}

// vapidPair generates a key pair the way hub-server init does (never a real credential).
func vapidPair(t *testing.T) (private, public string) {
	t.Helper()
	k, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(k.Bytes()), base64.RawURLEncoding.EncodeToString(k.PublicKey().Bytes())
}

func TestWebPushIsOffWithoutKeysAndOnWithAMatchingPair(t *testing.T) {
	base := map[string]string{"HUB_DATABASE_URL": "x"}
	cfg, err := Load(LoadOptions{LookupEnv: env(base), Overrides: Overrides{Dev: ptr(true)}})
	if err != nil || cfg.Push.Enabled() {
		t.Fatalf("no keys: push on %v, %v", cfg.Push.Enabled(), err)
	}
	private, public := vapidPair(t)
	cfg, err = Load(LoadOptions{LookupEnv: env(with(base, map[string]string{"HUB_VAPID_PUBLIC_KEY": public, "HUB_VAPID_PRIVATE_KEY": private})), Overrides: Overrides{Dev: ptr(true)}})
	if err != nil || !cfg.Push.Enabled() || cfg.Push.VAPIDPublicKey != public || cfg.Push.VAPIDPrivateKey != private {
		t.Fatalf("a pair: %+v, %v", cfg.Push.Enabled(), err)
	}
}

func TestWebPushKeysMustComeAsAMatchingPairAndNeverAppearInErrors(t *testing.T) {
	private, public := vapidPair(t)
	otherPrivate, _ := vapidPair(t)
	for name, keys := range map[string]map[string]string{
		"only the public key":  {"HUB_VAPID_PUBLIC_KEY": public},
		"only the private key": {"HUB_VAPID_PRIVATE_KEY": private},
		"a mismatched pair":    {"HUB_VAPID_PUBLIC_KEY": public, "HUB_VAPID_PRIVATE_KEY": otherPrivate},
		"not base64":           {"HUB_VAPID_PUBLIC_KEY": public, "HUB_VAPID_PRIVATE_KEY": "***"},
		"swapped":              {"HUB_VAPID_PUBLIC_KEY": private, "HUB_VAPID_PRIVATE_KEY": public},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Load(LoadOptions{LookupEnv: env(with(map[string]string{"HUB_DATABASE_URL": "x"}, keys)), Overrides: Overrides{Dev: ptr(true)}})
			if !IsValidationError(err) {
				t.Fatalf("want a validation error, got %v", err)
			}
			for _, secret := range []string{private, otherPrivate} {
				if strings.Contains(err.Error(), secret) {
					t.Fatalf("the error shows a private key: %v", err)
				}
			}
		})
	}
}

func TestTheVAPIDPrivateKeyCannotComeFromTheConfigFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "hub.yaml")
	if err := os.WriteFile(file, []byte("push:\n  vapid_private_key: abc\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(LoadOptions{File: file, LookupEnv: env(nil)}); err == nil {
		t.Fatal("a private key in a file that may be committed must be refused")
	}
}

func TestTheMasterKeyComesFromTheEnvironmentOrAFileAndNeverAppearsInErrors(t *testing.T) {
	k1, _ := secretbox.Generate("k1")
	k2, _ := secretbox.Generate("k2")
	load := func(m map[string]string) (Config, error) {
		m["HUB_DATABASE_URL"] = "postgres://x"
		return Load(LoadOptions{LookupEnv: env(m), Overrides: Overrides{Dev: ptr(true)}})
	}
	if cfg, err := load(map[string]string{}); err != nil {
		t.Fatalf("no master key is fine: %v", err)
	} else if keys, err := cfg.Secrets.Keys(); err != nil || len(keys) != 0 {
		t.Fatalf("no master key: %v %v", keys, err)
	}
	cfg, err := load(map[string]string{"HUB_MASTER_KEY": secretbox.Format(k2, k1)})
	if err != nil {
		t.Fatal(err)
	}
	if keys, _ := cfg.Secrets.Keys(); len(keys) != 2 || keys[0].ID != "k2" {
		t.Fatalf("the current key comes first: %v", keys)
	}
	file := filepath.Join(t.TempDir(), "master.key")
	if err := os.WriteFile(file, []byte("# keys\n"+secretbox.Format(k1)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if cfg, err := load(map[string]string{"HUB_MASTER_KEY_FILE": file}); err != nil {
		t.Fatal(err)
	} else if keys, _ := cfg.Secrets.Keys(); len(keys) != 1 || keys[0].ID != "k1" {
		t.Fatalf("from a file: %v", keys)
	}
	for name, m := range map[string]map[string]string{
		"both":       {"HUB_MASTER_KEY": secretbox.Format(k1), "HUB_MASTER_KEY_FILE": file},
		"malformed":  {"HUB_MASTER_KEY": "k1:" + secretbox.Format(k1)[3:6]},
		"no file":    {"HUB_MASTER_KEY_FILE": file + ".missing"},
		"duplicated": {"HUB_MASTER_KEY": secretbox.Format(k1, k1)},
	} {
		if _, err := load(m); err == nil {
			t.Errorf("%s: no error", name)
		} else if strings.Contains(err.Error(), secretbox.Format(k1)[3:]) {
			t.Errorf("%s: the error shows the key: %v", name, err)
		}
	}
}

func TestTheGitHubAPIURLIsHTTPSWithoutCredentials(t *testing.T) {
	load := func(u string) error {
		_, err := Load(LoadOptions{LookupEnv: env(map[string]string{"HUB_DATABASE_URL": "postgres://x", "HUB_GITHUB_API_URL": u}), Overrides: Overrides{Dev: ptr(true)}})
		return err
	}
	for _, ok := range []string{"", "https://github.acme.test/api/v3", "http://127.0.0.1:9999"} {
		if err := load(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"http://github.acme.test", "https://user:pw@github.acme.test", "github.acme.test", "ftp://x.test"} {
		if err := load(bad); err == nil || strings.Contains(err.Error(), "pw") {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

func TestDataDirIsRequiredAndAbsolute(t *testing.T) {
	base := map[string]string{"HUB_DATABASE_URL": "x"}
	for name, tc := range map[string]struct {
		dir     string
		wantErr string
	}{
		"unset":    {"", "HUB_DATA_DIR) is required"},
		"relative": {"data", "must be an absolute path"},
		"absolute": {"/var/lib/ai-hub", ""},
	} {
		t.Run(name, func(t *testing.T) {
			cfg, err := Load(LoadOptions{LookupEnv: env(with(base, map[string]string{"HUB_DATA_DIR": tc.dir})), Overrides: Overrides{Dev: ptr(true)}})
			switch {
			case tc.wantErr == "" && err != nil:
				t.Fatalf("unexpected error: %v", err)
			case tc.wantErr == "" && cfg.DataDir != tc.dir:
				t.Fatalf("DataDir = %q", cfg.DataDir)
			case tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)):
				t.Fatalf("error = %v, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}

func TestDataDirFromTheConfigFileAndTheEnvironment(t *testing.T) {
	file := filepath.Join(t.TempDir(), "hub.yaml")
	if err := os.WriteFile(file, []byte("dev: true\ndata_dir: /srv/from-file\ndatabase:\n  url: postgres://file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(LoadOptions{File: file, LookupEnv: func(string) (string, bool) { return "", false }})
	if err != nil || cfg.DataDir != "/srv/from-file" {
		t.Fatalf("file: %q, %v", cfg.DataDir, err)
	}
	cfg, err = Load(LoadOptions{File: file, LookupEnv: func(k string) (string, bool) { return "/srv/from-env", k == "HUB_DATA_DIR" }})
	if err != nil || cfg.DataDir != "/srv/from-env" {
		t.Fatalf("env should beat the file: %q, %v", cfg.DataDir, err)
	}
}
