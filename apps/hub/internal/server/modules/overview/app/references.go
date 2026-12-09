package app

import "github.com/martijnspitter/ai-hub/apps/hub/internal/shared/references"

// Reference is a pull request or an issue a message mentions (#267, #364); shared/references parses it, the web app reads the
// same forms (shared/lib/references.ts).
type Reference = references.Reference

// Kinds of Reference.
const (
	KindPullRequest = references.KindPullRequest
	KindIssue       = references.KindIssue
	KindEither      = references.KindEither
)

// ExtractReferences is references.Extract.
func ExtractReferences(markdown, repo string) []Reference { return references.Extract(markdown, repo) }

// ReferenceOfURL is references.OfURL.
func ReferenceOfURL(url string) (Reference, bool) { return references.OfURL(url) }
