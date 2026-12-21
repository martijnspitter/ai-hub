package domain

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// What changed between two versions of a diff (#849, ADR-0036 decisions 2 and 3, docs/design/diff-view.md §4). The hub has no checkout, so it
// asks the source: for the versions of a pull request, GitHub's compare of the two head commits. The answer is a diff like any other
// (`source.kind: compare`, its base the earlier head, its head the later one), kept once per pair in no version chain. Everything here is pure:
// which two versions can be compared and why not, and how GitHub's answer becomes the content.

// SourceKindCompare is the source of the diff of two versions of another diff.
const SourceKindCompare = "compare"

// Errors of comparing two versions. A hint says what to do next.
var (
	ErrInvalidComparison = kernel.Invalid("invalid_comparison", "these are not two different versions of one diff in this thread, the earlier first",
		"Compare a version with a later one of the same diff: get_artifact lists the versions, oldest first. Name the earlier one as from and the later one in the path.")
	ErrCompareNeedsCommits = kernel.Conflict("comparison_needs_commits", "a version has no commit to compare: its head is a working tree, not a commit",
		"A diff posted with `hub diff post --worktree` ends at uncommitted work. Commit it and post the diff again from the commit (`--commit` or `--range`), then compare.")
	ErrCompareHistoryRewritten = kernel.Conflict("comparison_history_rewritten", "the earlier version's head is not an ancestor of the later one's, or GitHub no longer has it (a force-push or a rebase)",
		"What the push changed can't be told after history was rewritten. Open the later version whole, or compare it with a version from after the rewrite.")
)

// errCompareNotAvailable is why a diff whose versions did not come from a pull request can't be compared by the hub: the hub only asks GitHub, and only
// about a pull request the thread references. The hint hands over the command that posts the same change by hand.
func errCompareNotAvailable(from, to string) error {
	return kernel.Conflict("comparison_not_available", "the hub can only compare the versions of a pull request, through the GitHub connection, and these did not come from one",
		fmt.Sprintf("Post the change by hand from a checkout: `hub diff post --range %s..%s` (a diff of the two heads).", short(from), short(to)))
}

// ComparePlan is what a comparison asks GitHub about: a pull request and the two commits.
type ComparePlan struct {
	Repo           string
	PR             int
	FromSHA, ToSHA string
}

// PlanCompare says what to ask the source for the change between two versions (from earlier, to later) of one diff: both need a commit for a head,
// and both need to be the diff of the same pull request of a repo. A version that is a worktree, or came from a local range or commit, can't be
// compared by the hub.
func PlanCompare(from, to DiffContent) (ComparePlan, error) {
	fromSHA, toSHA := HeadCommit(from), HeadCommit(to)
	if fromSHA == "" || toSHA == "" {
		return ComparePlan{}, ErrCompareNeedsCommits
	}
	fromSource, _ := DiffSourceOf(from)
	toSource, _ := DiffSourceOf(to)
	if fromSource == "" || fromSource != toSource {
		return ComparePlan{}, errCompareNotAvailable(fromSHA, toSHA)
	}
	return ComparePlan{Repo: to.Source.Repo, PR: to.Source.PR, FromSHA: fromSHA, ToSHA: toSHA}, nil
}

// GitHubComparison is what the hub reads of GitHub's compare of two commits (`GET /repos/{repo}/compare/{base}...{head}`).
type GitHubComparison struct {
	Status string // ahead, behind, diverged or identical: how the head is placed against the base
	Files  []GitHubFile
}

// ParseGitHubComparison reads GitHub's answer for a compare. A malformed answer is ErrGitHubAnswer.
func ParseGitHubComparison(body []byte) (GitHubComparison, error) {
	var raw struct {
		Status string          `json:"status"`
		Files  json.RawMessage `json:"files"`
	}
	if err := json.Unmarshal(body, &raw); err != nil || raw.Status == "" {
		return GitHubComparison{}, ErrGitHubAnswer
	}
	files := []GitHubFile{}
	if len(raw.Files) > 0 && string(raw.Files) != "null" {
		var err error
		if files, err = ParseGitHubFiles(raw.Files); err != nil {
			return GitHubComparison{}, err
		}
	}
	return GitHubComparison{Status: raw.Status, Files: files}, nil
}

// Followed says whether the later head is a descendant of the earlier one: what a push is. Anything else (diverged, behind) means history was
// rewritten, and the compare would show something other than what the push changed.
func (c GitHubComparison) Followed() bool { return c.Status == "ahead" || c.Status == "identical" }

// BuildComparisonDiff turns GitHub's compare of two versions' heads into a diff, as BuildPullRequestDiff does for a pull request (the same collapsing,
// the same secret guard per file). label is how the earlier version is called ("v1") in the name. It lists the first MaxGitHubFiles files; of more
// the diff says that some are not listed (at least one more: GitHub's compare gives no total).
func BuildComparisonDiff(pr GitHubPullRequest, plan ComparePlan, label string, files []GitHubFile, scan SecretScanner) GitHubDiff {
	b := &ghBuilder{scan: scan}
	b.filesURL = "https://github.com/" + pr.Repo + "/compare/" + plan.FromSHA + "..." + plan.ToSHA
	for _, f := range files[:min(len(files), MaxGitHubFiles)] {
		b.add(f)
	}
	title := b.clean(pr.Title, maxDiffTitle-40)
	if len(scan(title)) > 0 {
		title = ""
	}
	suffix := "changes since " + short(plan.FromSHA)
	if title != "" {
		title += " · " + suffix
	} else {
		title = strings.ToUpper(suffix[:1]) + suffix[1:]
	}
	d := DiffContent{
		Version: 1, Title: title,
		Source: DiffSource{Kind: SourceKindCompare, Repo: pr.Repo},
		Base:   DiffRevision{SHA: plan.FromSHA},
		Head:   DiffRevision{Ref: b.ref(pr.HeadRef), SHA: plan.ToSHA},
		Files:  b.files,
	}
	for _, f := range b.files {
		d.Stats.Additions += f.Additions
		d.Stats.Deletions += f.Deletions
		if f.Collapsed != nil {
			d.Stats.Collapsed++
		}
	}
	d.Stats.Files = len(b.files)
	if omitted := len(files) - len(b.files); omitted > 0 {
		d.Omitted = &DiffOmitted{Files: omitted, URL: b.filesURL}
	}
	return GitHubDiff{Content: d, Withheld: b.withheld, Name: comparisonName(label, pr), Revision: plan.ToSHA}
}

// comparisonName is the artifact's name: "Changes since v1 (acme/web-app#812)", in 80 characters.
func comparisonName(label string, pr GitHubPullRequest) string {
	name := "Changes since " + label
	if withWhere := fmt.Sprintf("%s (%s#%d)", name, pr.Repo, pr.Number); utf8.RuneCountInString(withWhere) <= MaxNameRunes {
		return withWhere
	}
	return name
}

// short is the first characters of a commit, as people write them.
func short(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}
