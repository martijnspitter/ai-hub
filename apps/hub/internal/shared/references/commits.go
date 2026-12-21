package references

import (
	"regexp"
	"strings"
)

// CommitRef is a commit a text mentions by its GitHub URL (#850): `https://github.com/acme/web-app/commit/<sha>` or
// `https://github.com/acme/web-app/pull/12/commits/<sha>`, the sha full or short (7 to 40 hex digits). Its link is built from the
// parts on github.com, never from the raw text. A bare sha in a sentence is no reference: too many words are hex.
type CommitRef struct {
	Repo  string // acme/web-app
	SHA   string // lower case, as written: 7 to 40 characters
	URL   string // https://github.com/acme/web-app/commit/<sha>
	Label string // acme/web-app@4e1c9d2: the repo and the first 7 characters
	Key   string // lower case repo, "@", the sha as written
}

// Sizes of a commit's sha: a short one is at least 7 characters, a full one 40.
const (
	MinSHALen = 7
	MaxSHALen = 40
)

var (
	commitSHA = `[0-9a-f]{7,40}`
	// Groups: 1 owner, 2 repo, 3 sha.
	commitRE = regexp.MustCompile(`(?i)https?://(?:www\.)?github\.com/(` + refOwner + `)/(` + refRepo + `)/(?:pull/` + refNumber + `/commits|commit)/(` + commitSHA + `)`)
	// owner/repo@sha, the label's form: groups 1 repo, 2 sha.
	typedCommitRE = regexp.MustCompile(`(?i)^(` + refOwner + `/` + refRepo + `)@(` + commitSHA + `)$`)
	bareSHARE     = regexp.MustCompile(`(?i)^` + commitSHA + `$`)
)

// Commits returns the commits a text mentions by their GitHub URL, once each, in order. Code is skipped. A sha followed by more hex or word
// characters is not one (a longer hash), and nor is a URL that is part of a longer word or path before it.
func Commits(markdown string) []CommitRef {
	text := withoutCode(markdown)
	seen := map[string]bool{}
	var out []CommitRef
	for _, m := range commitRE.FindAllStringSubmatchIndex(text, -1) {
		if !boundary(text, m[0], m[1], "@/.-", "-") {
			continue
		}
		ref := NewCommitRef(text[m[2]:m[3]]+"/"+text[m[4]:m[5]], text[m[6]:m[7]])
		if !seen[ref.Key] {
			seen[ref.Key] = true
			out = append(out, ref)
		}
	}
	return out
}

// NewCommitRef builds a commit's reference from its repo and sha (7 to 40 hex digits, any case).
func NewCommitRef(repo, sha string) CommitRef {
	sha = strings.ToLower(sha)
	return CommitRef{
		Repo: repo, SHA: sha, URL: "https://github.com/" + repo + "/commit/" + sha,
		Label: repo + "@" + sha[:min(len(sha), MinSHALen)], Key: strings.ToLower(repo) + "@" + sha,
	}
}

// CommitOfURL is the commit a URL is, or false for anything else (another host, a pull request, a URL with more around it).
func CommitOfURL(url string) (CommitRef, bool) {
	refs := Commits(url)
	if len(refs) != 1 {
		return CommitRef{}, false
	}
	if loc := commitRE.FindStringIndex(url); loc[0] != 0 || (loc[1] != len(url) && !strings.ContainsRune("/?#", rune(url[loc[1]]))) {
		return CommitRef{}, false
	}
	return refs[0], true
}

// ParseTypedCommit reads a commit as a person types it for an operation: its GitHub URL, `owner/repo@4e1c9d2` (the label's form) or a bare
// sha, which takes threadRepo (`acme/web-app` or `github.com/acme/web-app`, "" when the thread has none).
func ParseTypedCommit(v, threadRepo string) (CommitRef, bool) {
	v = strings.TrimSpace(v)
	if r, ok := CommitOfURL(v); ok {
		return r, true
	}
	if m := typedCommitRE.FindStringSubmatch(v); m != nil {
		return NewCommitRef(m[1], m[2]), true
	}
	if repo := ThreadRepo(threadRepo); repo != "" && bareSHARE.MatchString(v) {
		return NewCommitRef(repo, v), true
	}
	return CommitRef{}, false
}

// SameCommit says two shas (7 to 40 characters, lower case) name the same commit: one is the start of the other.
func SameCommit(a, b string) bool {
	return len(a) >= MinSHALen && len(b) >= MinSHALen && (strings.HasPrefix(a, b) || strings.HasPrefix(b, a))
}
