package client

import "testing"

func TestShortRepoDropsTheHost(t *testing.T) {
	for repo, want := range map[string]string{
		"github.com/acme/web-app":                  "acme/web-app",
		"gitlab.acme.test:8443/platform/infra/api": "platform/infra/api",
		"web-app": "web-app",
	} {
		if got := ShortRepo(repo); got != want {
			t.Errorf("ShortRepo(%q) = %q, want %q", repo, got, want)
		}
	}
}
