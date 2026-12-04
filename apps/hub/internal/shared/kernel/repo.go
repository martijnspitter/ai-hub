package kernel

import (
	"regexp"
	"strings"
)

// repoPattern is a normalised remote: a lowercase host with a dot (and maybe a port), then path segments.
var repoPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+(:[0-9]{1,5})?(/[A-Za-z0-9._~-]+)+$`)

// ValidRepo reports whether repo is a normalised git remote (github.com/acme/web-app): a host and a path, no
// scheme, user info, local path, dot segments or .git suffix (ADR-0013). Runner inventories, thread sessions and
// the Hub-Repo header all name repos this way.
func ValidRepo(repo string) bool {
	if len(repo) > 200 || !repoPattern.MatchString(repo) || strings.HasSuffix(repo, ".git") {
		return false
	}
	for _, seg := range strings.Split(repo, "/")[1:] {
		if seg == "." || seg == ".." {
			return false
		}
	}
	return true
}
