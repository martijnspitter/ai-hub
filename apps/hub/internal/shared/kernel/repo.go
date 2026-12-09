package kernel

import (
	"net/url"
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

// NormalizeRemote turns a git remote URL into the hub's repo form, host/path (github.com/acme/web-app), the only way
// a repo leaves this machine (ADR-0013). Local paths and file URLs aren't repos the hub can know: ok is false.
func NormalizeRemote(remote string) (repo string, ok bool) {
	remote = strings.TrimSpace(remote)
	var host, path string
	switch {
	case strings.Contains(remote, "://"):
		u, err := url.Parse(remote)
		if err != nil || u.Host == "" {
			return "", false
		}
		switch u.Scheme {
		case "https", "http":
			host = u.Host
			if p := u.Port(); p == "443" || p == "80" {
				host = u.Hostname()
			}
		case "ssh", "git", "git+ssh":
			host = u.Hostname() // the ssh port says nothing about the repo
		default:
			return "", false // file:// and the like
		}
		path = u.Path
	case strings.HasPrefix(remote, "/") || strings.HasPrefix(remote, ".") || strings.HasPrefix(remote, "~"):
		return "", false
	default: // scp-like: [user@]host:path
		at, colon := strings.Index(remote, "@"), strings.Index(remote, ":")
		if colon < 0 || (at >= 0 && at > colon) {
			return "", false
		}
		host, path = remote[at+1:colon], remote[colon+1:]
	}
	path = strings.TrimSuffix(strings.Trim(path, "/"), ".git")
	if host == "" || path == "" || !strings.Contains(host, ".") || strings.Contains(path, "..") {
		return "", false
	}
	return strings.ToLower(host) + "/" + path, true
}
