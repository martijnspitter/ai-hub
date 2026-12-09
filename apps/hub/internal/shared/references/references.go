// Package references finds the pull requests and issues a text mentions (#267, #364): a GitHub URL, `owner/repo#12`, and
// `#12` in a thread with a repo. Pure, and the same forms the web app reads (shared/lib/references.ts).
package references

import (
	"regexp"
	"strconv"
	"strings"
)

// Reference is a pull request or an issue a message mentions (#267, #364), parsed into parts: its link is built from
// them on github.com, never from the raw text. The web app reads the same forms (shared/lib/references.ts).
type Reference struct {
	Kind   string // pull_request, issue or either: `owner/repo#12` is one of the two
	Repo   string // acme/web-app
	Number int
	URL    string
	Label  string // acme/web-app#12
	Key    string // the same item whatever way it was written, lower case
}

// Kinds of Reference.
const (
	KindPullRequest = "pull_request"
	KindIssue       = "issue"
	KindEither      = "either"
)

const (
	refOwner  = `[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?`
	refRepo   = `[A-Za-z0-9._-]+`
	refNumber = `[1-9][0-9]{0,8}`
	refAnchor = `#(?:issuecomment-|discussion_r|pullrequestreview-)[0-9]+`
)

// Go's regexps have no look-behind or look-ahead: the boundaries are checked by hand around each match. Groups: 1 owner,
// 2 repo, 3 pull|issues, 4 number, 5 anchor, 6 commit sha | 7 owner, 8 repo, 9 number | 10 number.
var referenceRE = regexp.MustCompile(`(?i)` + strings.Join([]string{
	`https?://(?:www\.)?github\.com/(` + refOwner + `)/(` + refRepo + `)/(?:(pull|issues)/(` + refNumber + `)(` + refAnchor + `)?|commit/([0-9a-f]{7,40}))`,
	`(` + refOwner + `)/(` + refRepo + `)#(` + refNumber + `)`,
	`#(` + refNumber + `)`,
}, "|"))

var (
	codeFenceRE  = regexp.MustCompile("(?m)^ {0,3}(`{3,}|~{3,})[^\n]*\n(?s:.*?)(?:\n {0,3}(?:`{3,}|~{3,})[`~]*[ \t]*$|\\z)")
	inlineCodeRE = regexp.MustCompile("(`+)[^`]*?`+")
	ordinalRE    = regexp.MustCompile(`([A-Za-z]+)\.?\s+$`)
	githubRepoRE = regexp.MustCompile(`(?i)^(?:github\.com/)?(` + refOwner + `/` + refRepo + `)$`)
	ordinals     = map[string]bool{"step": true, "number": true, "no": true, "nr": true, "item": true, "point": true, "rule": true, "option": true}
)

func isWord(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// boundary reports whether text[start:end] stands alone: the byte before it isn't in before and the one after it isn't
// in after (or the text ends).
func boundary(text string, start, end int, before, after string) bool {
	if start > 0 {
		c := text[start-1]
		if isWord(c) || strings.IndexByte(before, c) >= 0 {
			return false
		}
	}
	if end < len(text) {
		c := text[end]
		if isWord(c) || strings.IndexByte(after, c) >= 0 {
			return false
		}
	}
	return true
}

// ThreadRepo gives `acme/web-app` for `github.com/acme/web-app` or `acme/web-app`, and "" for any other host or form.
func ThreadRepo(repo string) string {
	m := githubRepoRE.FindStringSubmatch(strings.TrimSpace(repo))
	if m == nil {
		return ""
	}
	return m[1]
}

func withoutCode(markdown string) string {
	return inlineCodeRE.ReplaceAllString(codeFenceRE.ReplaceAllString(markdown, "\n"), " ")
}

// Extract returns the pull requests and issues a message body mentions, once each, in order: a GitHub URL,
// `owner/repo#12`, and `#12` when repo (the thread's, as `github.com/acme/web-app` or `acme/web-app`) is known. Code is
// skipped, and so are commits and anything else.
func Extract(markdown, repo string) []Reference {
	refs, _ := extract(markdown, repo, false)
	return refs
}

// Mentions is Extract for a message whose thread's repo isn't known where it is read: the named references (a URL or
// `owner/repo#12`), and the numbers of the bare `#12` ones, which take the repo of their thread when it is. Code is skipped.
func Mentions(markdown string) (named []Reference, bare []int) {
	return extract(markdown, "", true)
}

func extract(markdown, repo string, collectBare bool) (out []Reference, bare []int) {
	text := withoutCode(markdown)
	threadRepo := ThreadRepo(repo)
	seen := map[string]bool{}
	seenBare := map[int]bool{}
	for _, m := range referenceRE.FindAllStringSubmatchIndex(text, -1) {
		g := func(i int) string {
			if m[2*i] < 0 {
				return ""
			}
			return text[m[2*i]:m[2*i+1]]
		}
		start, end := m[0], m[1]
		var ref Reference
		switch {
		case g(1) != "": // a GitHub URL
			if !boundary(text, start, end, "@/.-", "/-") || g(6) != "" {
				continue // not alone, or a commit
			}
			kind := KindIssue
			if strings.EqualFold(g(3), "pull") {
				kind = KindPullRequest
			}
			ref = newReference(kind, g(1)+"/"+g(2), g(4))
		case g(7) != "":
			if !boundary(text, start, end, "@/.:-", "-") {
				continue
			}
			ref = newReference(KindEither, g(7)+"/"+g(8), g(9))
		default:
			if !boundary(text, start, end, "&@/.#:-", "-") || isOrdinal(text[:start]) {
				continue
			}
			if threadRepo == "" {
				if n, _ := strconv.Atoi(g(10)); collectBare && !seenBare[n] {
					seenBare[n] = true
					bare = append(bare, n)
				}
				continue
			}
			ref = newReference(KindEither, threadRepo, g(10))
		}
		if !seen[ref.Key] {
			seen[ref.Key] = true
			out = append(out, ref)
		}
	}
	return out, bare
}

func isOrdinal(before string) bool {
	m := ordinalRE.FindStringSubmatch(before)
	return m != nil && ordinals[strings.ToLower(m[1])]
}

func newReference(kind, repo, number string) Reference {
	n, _ := strconv.Atoi(number)
	path := "issues" // "either" too: /issues/12 redirects to a pull request
	if kind == KindPullRequest {
		path = "pull"
	}
	return Reference{
		Kind: kind, Repo: repo, Number: n,
		URL:   "https://github.com/" + repo + "/" + path + "/" + number,
		Label: repo + "#" + number,
		Key:   strings.ToLower(repo) + "#" + number,
	}
}

// OfURL is the reference a URL is (a link@1 card's), or false for another host or another page of a repo.
func OfURL(url string) (Reference, bool) {
	refs := Extract(url, "")
	if len(refs) != 1 || !referenceRE.MatchString(url) {
		return Reference{}, false
	}
	if loc := referenceRE.FindStringIndex(url); loc[0] != 0 || loc[1] != len(url) {
		return Reference{}, false
	}
	return refs[0], true
}
