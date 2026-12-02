package kernel

import "testing"

func TestValidRepoAcceptsNormalisedRemotesOnly(t *testing.T) {
	for _, repo := range []string{
		"/Users/anna/src/web-app", "~/src/web-app", "file:///srv/git/web-app", "https://github.com/acme/web-app",
		"git@github.com:acme/web-app.git", "github.com/acme/web-app.git", "github.com/acme/../web-app", "C:\\src\\web-app",
		"web-app", "localhost/acme/web-app", "anna:secret@github.com/acme/web-app", "",
	} {
		if ValidRepo(repo) {
			t.Errorf("ValidRepo(%q) = true", repo)
		}
	}
	for _, repo := range []string{"github.com/acme/web-app", "gitlab.acme.test:8443/platform/infra/api"} {
		if !ValidRepo(repo) {
			t.Errorf("ValidRepo(%q) = false", repo)
		}
	}
}
