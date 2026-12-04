package domain

import (
	"testing"
)

func TestCommandsComeFromTheHub(t *testing.T) {
	got := CommandsFor(ItemHubLogin, "https://hub.acme.test", "0.3.5")
	if len(got) != 2 || got[0].Key != "install" ||
		got[0].Command != "curl -fsSL https://github.com/martijnspitter/ai-hub/releases/latest/download/install.sh | sh -s -- --version v0.3.5" ||
		got[1].Command != "hub login --server https://hub.acme.test" {
		t.Fatalf("hub login: %+v", got)
	}
	// A dev build has no release to install.
	if got := CommandsFor(ItemHubLogin, "http://127.0.0.1:8080", ""); len(got) != 1 || got[0].Key != "login" {
		t.Fatalf("dev build: %+v", got)
	}
	if got := CommandsFor(ItemRunner, "https://hub.acme.test", ""); len(got) != 2 ||
		got[0].Command != "hub daemon login --server https://hub.acme.test" {
		t.Fatalf("runner: %+v", got)
	}
	if got := CommandsFor(ItemFirstMessage, "https://hub.acme.test", ""); got == nil || len(got) != 0 {
		t.Fatalf("no commands must be an empty list, got %#v", got)
	}
}

func TestAnUnusualURLIsQuoted(t *testing.T) {
	got := CommandsFor(ItemHubLogin, "https://hub.acme.test/a b';x", "")
	if want := `hub login --server 'https://hub.acme.test/a b'\'';x'`; got[0].Command != want {
		t.Fatalf("got %q, want %q", got[0].Command, want)
	}
}
