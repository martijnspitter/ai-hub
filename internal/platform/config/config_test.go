package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func env(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) {
		v, ok := m[k]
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

func TestUnknownFileKeyIsRejected(t *testing.T) {
	file := filepath.Join(t.TempDir(), "hub.yaml")
	if err := os.WriteFile(file, []byte("databse:\n  url: x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(LoadOptions{File: file, LookupEnv: env(nil)}); err == nil {
		t.Fatal("expected error for unknown key")
	}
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
		{"prod https ok", map[string]string{"HUB_DATABASE_URL": "x", "HUB_PUBLIC_URL": "https://hub.example.com"}, false, ""},
		{"prod localhost http ok", map[string]string{"HUB_DATABASE_URL": "x", "HUB_PUBLIC_URL": "http://localhost:8080"}, false, ""},
		{"bad log level", map[string]string{"HUB_DATABASE_URL": "x", "HUB_LOG_LEVEL": "loud"}, true, "log.level"},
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
