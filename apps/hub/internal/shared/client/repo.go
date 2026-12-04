package client

import "strings"

// ShortRepo is how a repo shows next to a message or session: the normalised remote without its host
// (github.com/acme/web-app → acme/web-app), as in "Anna's agent · acme/web-app".
func ShortRepo(repo string) string {
	if _, path, ok := strings.Cut(repo, "/"); ok {
		return path
	}
	return repo
}
