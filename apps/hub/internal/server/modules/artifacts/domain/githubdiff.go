package domain

import (
	"encoding/json"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// A diff from the GitHub connection (docs/design/diff-view.md §3, source B; #445). The hub reads a pull request's files through the org's
// GitHub App and turns them into the same DiffContent the CLI posts: what GitHub says is a diff, never something the hub computes
// (ADR-0006). Nobody can fix GitHub's content, so the secret guard works **per file** here: a file with a secret in its rows is withheld
// (its path and counts stay, its rows don't), never the whole diff refused (CheckDiff, which a diff posted by a person gets). Everything
// GitHub doesn't give, or the hub's limits don't allow, arrives collapsed with a link to the file on GitHub.

// MaxGitHubFiles is how many files of a pull request the hub lists: the limit of a diff (MaxDiffFiles).
const MaxGitHubFiles = MaxDiffFiles

// githubBudget is how many bytes of files the builder keeps before it collapses the rest as large: below MaxDiffBytes, so the
// document with its names and stats still fits.
const githubBudget = MaxDiffBytes - 256<<10

// SourceKindPR is the source of a diff of a pull request.
const SourceKindPR = "pr"

// GitHubPullRequest is what the hub reads of a pull request (GitHub's `GET /repos/{repo}/pulls/{n}`).
type GitHubPullRequest struct {
	Repo         string // acme/web-app, as GitHub spells it
	Number       int
	Title        string
	BaseRef      string
	BaseSHA      string
	HeadRef      string
	HeadSHA      string
	ChangedFiles int // how many files the pull request changes, whether GitHub lists them all or not
}

// GitHubFile is one file of a pull request (GitHub's `GET /repos/{repo}/pulls/{n}/files`).
type GitHubFile struct {
	Filename         string
	PreviousFilename string
	Status           string // added, removed, modified, renamed, copied, changed, unchanged
	Additions        int
	Deletions        int
	Patch            *string // nil: GitHub gives no patch (a binary file, or a diff too large)
	BlobURL          string
}

// ErrGitHubAnswer is what a GitHub answer the hub can't read is.
var ErrGitHubAnswer = kernel.Unavailable("github_unavailable", "GitHub's answer is not a pull request the hub can read",
	"Try again in a moment. If it keeps failing, the hub and GitHub may disagree about the API's shape: see the hub's log.")

// ParseGitHubPullRequest reads GitHub's answer for one pull request. A malformed answer is ErrGitHubAnswer.
func ParseGitHubPullRequest(body []byte) (GitHubPullRequest, error) {
	var raw struct {
		Number       int    `json:"number"`
		Title        string `json:"title"`
		ChangedFiles int    `json:"changed_files"`
		Head         struct {
			Ref string `json:"ref"`
			SHA string `json:"sha"`
		} `json:"head"`
		Base struct {
			Ref  string `json:"ref"`
			SHA  string `json:"sha"`
			Repo struct {
				FullName string `json:"full_name"`
			} `json:"repo"`
		} `json:"base"`
	}
	if err := json.Unmarshal(body, &raw); err != nil || raw.Number < 1 || !validRepoName(raw.Base.Repo.FullName) {
		return GitHubPullRequest{}, ErrGitHubAnswer
	}
	pr := GitHubPullRequest{
		Repo: raw.Base.Repo.FullName, Number: raw.Number, Title: raw.Title, ChangedFiles: raw.ChangedFiles,
		BaseRef: raw.Base.Ref, BaseSHA: strings.ToLower(raw.Base.SHA), HeadRef: raw.Head.Ref, HeadSHA: strings.ToLower(raw.Head.SHA),
	}
	if !isHexSHA(pr.HeadSHA) || !isHexSHA(pr.BaseSHA) {
		return GitHubPullRequest{}, ErrGitHubAnswer
	}
	return pr, nil
}

// ParseGitHubFiles reads GitHub's list of a pull request's files (a JSON array).
func ParseGitHubFiles(body []byte) ([]GitHubFile, error) {
	var raw []struct {
		Filename         string  `json:"filename"`
		PreviousFilename string  `json:"previous_filename"`
		Status           string  `json:"status"`
		Additions        int     `json:"additions"`
		Deletions        int     `json:"deletions"`
		Patch            *string `json:"patch"`
		BlobURL          string  `json:"blob_url"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, ErrGitHubAnswer
	}
	out := make([]GitHubFile, len(raw))
	for i, f := range raw {
		if f.Filename == "" || f.Additions < 0 || f.Deletions < 0 {
			return nil, ErrGitHubAnswer
		}
		out[i] = GitHubFile{Filename: f.Filename, PreviousFilename: f.PreviousFilename, Status: f.Status, Additions: f.Additions, Deletions: f.Deletions, Patch: f.Patch, BlobURL: f.BlobURL}
	}
	return out, nil
}

// SourceKey is how the hub names a pull request's diff: lower case, as the references of a thread are.
func SourceKey(repo string, number int) string {
	return "pr:" + strings.ToLower(repo) + "#" + strconv.Itoa(number)
}

// DiffSourceOf says what a diff content is a diff of, when it is of a pull request of a repo (a thread keeps one per pull request, and
// a push adds a version): its key and the commit its head is. Without a source (a worktree, a commit, a range) the key is empty and the
// revision is the head's commit, when it has one: it is what a comparison of two versions asks about (#849).
func DiffSourceOf(d DiffContent) (source, revision string) {
	if d.Source.Kind != SourceKindPR || d.Source.PR < 1 || !validRepoName(d.Source.Repo) {
		return "", HeadCommit(d)
	}
	return SourceKey(d.Source.Repo, d.Source.PR), d.Head.SHA
}

// HeadCommit is the commit a diff's head is, or "" when it has none (a worktree's head is the working tree).
func HeadCommit(d DiffContent) string {
	if d.Head.Dirty {
		return ""
	}
	return d.Head.SHA
}

// validRepoName accepts owner/name with the characters GitHub allows.
func validRepoName(repo string) bool {
	owner, name, ok := strings.Cut(repo, "/")
	if !ok || owner == "" || name == "" || strings.Contains(name, "/") {
		return false
	}
	return !strings.ContainsFunc(owner+name, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' && r != '_' && r != '.'
	})
}

// GitHubDiff is a pull request turned into a diff: the content (CheckDiff checks it before it is kept) and the files the secret guard
// withheld, for the admin.
type GitHubDiff struct {
	Content  DiffContent
	Withheld []WithheldFile
	Name     string // the artifact's name: 1 to 80 characters, one line
	// Source is how the hub looks the diff up (SourceKey, CommitSourceKey) and Revision the commit its head is.
	Source, Revision string
}

// BuildPullRequestDiff turns a pull request and its files into a diff (the first MaxGitHubFiles of them), collapsing what a reviewer
// doesn't need and what GitHub or the limits don't allow, and withholding every file the secret guard finds a secret in (scan).
func BuildPullRequestDiff(pr GitHubPullRequest, files []GitHubFile, scan SecretScanner) GitHubDiff {
	return buildGitHubDiff(ghSource{
		diff:  DiffSource{Kind: SourceKindPR, Repo: pr.Repo, PR: pr.Number},
		title: pr.Title, baseRef: pr.BaseRef, baseSHA: pr.BaseSHA, headRef: pr.HeadRef, headSHA: pr.HeadSHA, changed: pr.ChangedFiles,
		filesURL: "https://github.com/" + pr.Repo + "/pull/" + strconv.Itoa(pr.Number) + "/files",
		name:     func(title string) string { return diffName(title, pr) },
		key:      SourceKey(pr.Repo, pr.Number),
	}, files, scan)
}

// ghSource is what the builder needs to know of what it makes a diff of: a pull request, or a commit.
type ghSource struct {
	diff                               DiffSource
	title                              string
	baseRef, baseSHA, headRef, headSHA string
	changed                            int    // how many files the source changes, whether GitHub lists them all or not
	filesURL                           string // where to see the files on GitHub: a file with no link of its own, and the files left out
	name                               func(title string) string
	key                                string // the source key of the diff
}

func buildGitHubDiff(src ghSource, files []GitHubFile, scan SecretScanner) GitHubDiff {
	b := &ghBuilder{scan: scan, filesURL: src.filesURL}
	for _, f := range files[:min(len(files), MaxGitHubFiles)] {
		b.add(f)
	}
	title := b.clean(src.title, maxDiffTitle)
	if len(scan(title)) > 0 {
		title = ""
	}
	d := DiffContent{
		Version: 1, Title: title, Source: src.diff,
		Base:  DiffRevision{Ref: b.ref(src.baseRef), SHA: src.baseSHA},
		Head:  DiffRevision{Ref: b.ref(src.headRef), SHA: src.headSHA},
		Files: b.files,
	}
	for _, f := range b.files {
		d.Stats.Additions += f.Additions
		d.Stats.Deletions += f.Deletions
		if f.Collapsed != nil {
			d.Stats.Collapsed++
		}
	}
	d.Stats.Files = len(b.files)
	if omitted := max(src.changed, len(files)) - len(b.files); omitted > 0 {
		d.Omitted = &DiffOmitted{Files: omitted, URL: src.filesURL}
	}
	return GitHubDiff{Content: d, Withheld: b.withheld, Name: src.name(title), Source: src.key, Revision: src.headSHA}
}

// diffName is the artifact's name: the pull request's title and where it is, in 80 characters.
func diffName(title string, pr GitHubPullRequest) string {
	where := pr.Repo + "#" + strconv.Itoa(pr.Number)
	if title == "" {
		return where
	}
	suffix := " (" + where + ")"
	room := MaxNameRunes - utf8.RuneCountInString(suffix)
	if room < 10 {
		return where
	}
	if utf8.RuneCountInString(title) > room {
		title = string([]rune(title)[:room-1]) + "…"
	}
	return title + suffix
}

type ghBuilder struct {
	filesURL string // where to see what the hub could not keep, on GitHub: the source's files, or a comparison
	scan     SecretScanner
	files    []DiffFile
	withheld []WithheldFile
	size     int
}

// clean is s on one line, without control characters, at most limit characters.
func (b *ghBuilder) clean(s string, limit int) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return -1
		}
		return r
	}, strings.TrimSpace(s))
	if utf8.RuneCountInString(s) > limit {
		s = string([]rune(s)[:limit])
	}
	return s
}

// ref is a branch name for the diff, or empty when it is not one the diff may show (it holds a secret).
func (b *ghBuilder) ref(s string) string {
	s = b.clean(s, maxDiffName)
	if len(b.scan(s)) > 0 {
		return ""
	}
	return s
}

// fileURL is where to see a file's change on GitHub: GitHub's own link to it, or the source's files.
func (b *ghBuilder) fileURL(f GitHubFile) string {
	if strings.HasPrefix(f.BlobURL, "https://github.com/") && !strings.ContainsFunc(f.BlobURL, unicode.IsSpace) && len(f.BlobURL) <= maxDiffPath && len(b.scan(f.BlobURL)) == 0 {
		return f.BlobURL
	}
	return b.filesURL
}

func (b *ghBuilder) add(f GitHubFile) {
	n := len(b.files) + 1
	out := DiffFile{Path: b.clean(f.Filename, maxDiffPath), Status: statusOf(f), Additions: f.Additions, Deletions: f.Deletions, Hunks: []DiffHunk{}}
	if out.Status == "R" {
		if out.OldPath = b.clean(f.PreviousFilename, maxDiffPath); out.OldPath == "" {
			out.Status = "M"
		}
	}
	if out.Path == "" || b.pathUsed(out.Path) {
		out.Path = "(file " + strconv.Itoa(n) + ")"
	}
	// A name the secret guard finds a secret in is not shown: the file is withheld under a stand-in name.
	if rule := firstRule(b.scan, out.Path, out.OldPath); rule != "" {
		out.Path, out.OldPath, out.Status = "(withheld file "+strconv.Itoa(n)+")", "", "M"
		out.Collapsed = &DiffCollapsed{Reason: "withheld", Lines: f.Additions + f.Deletions}
		b.withheld = append(b.withheld, WithheldFile{Path: out.Path, Rule: rule})
		b.files = append(b.files, out)
		return
	}
	url := b.fileURL(f)
	changes := f.Additions + f.Deletions
	switch reason := collapseByName(out.Path); {
	case reason != "":
		out.Collapsed = &DiffCollapsed{Reason: reason, Lines: changes}
	case f.Patch == nil && changes == 0 && out.Status != "R":
		out.Collapsed = &DiffCollapsed{Reason: "binary"}
	case f.Patch == nil && changes == 0:
		// a rename with no change: nothing to show but the rename
	case f.Patch == nil:
		out.Collapsed = &DiffCollapsed{Reason: "large", Lines: changes, URL: url}
	default:
		b.patch(&out, *f.Patch, url)
	}
	b.keep(out, url)
}

func (b *ghBuilder) pathUsed(p string) bool {
	for _, f := range b.files {
		if f.Path == p {
			return true
		}
	}
	return false
}

// keep adds the file, or collapses it as large when the document has no room left for its rows.
func (b *ghBuilder) keep(f DiffFile, url string) {
	n := fileSize(f)
	if len(f.Hunks) > 0 && b.size+n > githubBudget {
		f.Hunks, f.Collapsed = []DiffHunk{}, &DiffCollapsed{Reason: "large", Lines: f.Additions + f.Deletions, URL: url}
		n = fileSize(f)
	}
	b.size += n
	b.files = append(b.files, f)
}

func fileSize(f DiffFile) int {
	raw, _ := json.Marshal(f)
	return len(raw)
}

// patch reads a file's patch into hunks. What can't be shown is collapsed: a patch that isn't what GitHub counted (cut), too many
// rows, a very long line, a NUL; and a file the secret guard finds a secret in is withheld.
func (b *ghBuilder) patch(out *DiffFile, patch, url string) {
	hunks, ok := parsePatch(patch)
	adds, dels, rows := 0, 0, 0
	for _, h := range hunks {
		rows += len(h.Lines)
		for _, l := range h.Lines {
			switch l.T {
			case "+":
				adds++
			case "-":
				dels++
			}
			if utf8.RuneCountInString(l.S) > MaxDiffLineChars {
				ok = false
			}
		}
	}
	lines := out.Additions + out.Deletions
	switch {
	case !ok || adds != out.Additions || dels != out.Deletions || len(hunks) == 0, rows > MaxDiffFileRows:
		out.Collapsed = &DiffCollapsed{Reason: "large", Lines: lines, URL: url}
	case hasGeneratedMarker(hunks):
		out.Collapsed = &DiffCollapsed{Reason: "generated", Lines: lines}
	default:
		if rule := hunksRule(b.scan, hunks); rule != "" {
			out.Collapsed = &DiffCollapsed{Reason: "withheld", Lines: lines}
			b.withheld = append(b.withheld, WithheldFile{Path: out.Path, Rule: rule})
			return
		}
		out.Hunks = hunks
	}
}

// statusOf maps GitHub's file status to the diff's letters.
func statusOf(f GitHubFile) string {
	switch f.Status {
	case "added":
		return "A"
	case "removed":
		return "D"
	case "renamed":
		return "R"
	}
	return "M"
}

var (
	lockNames      = map[string]bool{"package-lock.json": true, "npm-shrinkwrap.json": true, "pnpm-lock.yaml": true, "go.sum": true, "go.work.sum": true, "packages.lock.json": true, "gradle.lockfile": true, "Package.resolved": true, "deno.lock": true}
	generatedNames = regexp.MustCompile(`(?i)(\.gen\.[a-z0-9]+|\.generated\.[a-z0-9]+|_generated\.[a-z0-9]+|_gen\.go|\.pb\.(go|cc|h)|_pb2(_grpc)?\.pyi?|\.g\.dart|\.min\.(js|css)|\.map)$`)
	generatedMark  = regexp.MustCompile(`@generated|Code generated .* DO NOT EDIT`)
)

// collapseByName is the reason a file is collapsed by its name alone, as the CLI does (lock files, generated code and bundles), or "".
func collapseByName(p string) string {
	base := path.Base(p)
	switch {
	case lockNames[base] || strings.HasSuffix(base, ".lock") || strings.HasSuffix(base, ".lockb"):
		return "lock"
	case generatedNames.MatchString(base):
		return "generated"
	}
	return ""
}

// hasGeneratedMarker looks at the first rows of a file that starts at its top for the markers code generators write.
func hasGeneratedMarker(hunks []DiffHunk) bool {
	h := hunks[0]
	if h.OldStart > 1 && h.NewStart > 1 {
		return false
	}
	for i, l := range h.Lines {
		if i >= 10 {
			break
		}
		if generatedMark.MatchString(l.S) {
			return true
		}
	}
	return false
}

// firstRule is the rule of the first secret the guard finds in any of the texts, or "".
func firstRule(scan SecretScanner, texts ...string) string {
	for _, t := range texts {
		if found := scan(t); len(found) > 0 {
			return found[0].Rule
		}
	}
	return ""
}

// hunksRule is the rule of the first secret the guard finds in the rows or the header of a hunk, or "". A hunk is scanned as one text, as
// CheckDiff does, so a rule that spans lines still hits.
func hunksRule(scan SecretScanner, hunks []DiffHunk) string {
	for _, h := range hunks {
		texts := make([]string, 0, len(h.Lines)+1)
		texts = append(texts, h.Header)
		for _, l := range h.Lines {
			texts = append(texts, l.S)
		}
		if found := scan(strings.Join(texts, "\n")); len(found) > 0 {
			return found[0].Rule
		}
	}
	return ""
}

var hunkHeader = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@ ?(.*)$`)

// parsePatch reads the unified diff GitHub gives for a file: hunks with their rows, numbered from each hunk's starts so that what it
// returns adds up by construction. ok is false when the text is not one (a NUL, a row before any header, a row of an unknown kind) or a
// hunk has other rows than its header counts (a cut patch).
func parsePatch(patch string) (hunks []DiffHunk, ok bool) {
	if strings.ContainsRune(patch, 0) {
		return nil, false
	}
	var cur *DiffHunk
	var oldNo, newNo, wantOld, wantNew int
	flush := func() bool {
		if cur == nil {
			return true
		}
		hunks = append(hunks, *cur)
		return cur.OldLines == wantOld && cur.NewLines == wantNew
	}
	for _, line := range strings.Split(patch, "\n") {
		if m := hunkHeader.FindStringSubmatch(line); m != nil {
			if !flush() {
				return nil, false
			}
			oldStart, newStart := atoi(m[1]), atoi(m[3])
			cur = &DiffHunk{OldStart: oldStart, NewStart: newStart, Header: headerText(m[5]), Lines: []DiffLine{}}
			oldNo, newNo, wantOld, wantNew = oldStart, newStart, headerCount(m[2]), headerCount(m[4])
			continue
		}
		if cur == nil {
			if line == "" {
				continue
			}
			return nil, false
		}
		var t, text string
		switch {
		case line == "":
			if cur.OldLines >= wantOld && cur.NewLines >= wantNew {
				continue // the patch's last newline
			}
			t = " " // a context row of an empty line, whose single space was trimmed
		case line[0] == '\\':
			continue // "\ No newline at end of file"
		case line[0] == ' ' || line[0] == '+' || line[0] == '-':
			t, text = line[:1], strings.TrimSuffix(line[1:], "\r")
		default:
			return nil, false
		}
		row := DiffLine{T: t, S: text}
		if t != "+" {
			n := oldNo
			row.O = &n
			oldNo++
			cur.OldLines++
		}
		if t != "-" {
			n := newNo
			row.N = &n
			newNo++
			cur.NewLines++
		}
		cur.Lines = append(cur.Lines, row)
	}
	if !flush() {
		return nil, false
	}
	return hunks, true
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// headerCount is a hunk header's count: omitted means 1.
func headerCount(s string) int {
	if s == "" {
		return 1
	}
	return atoi(s)
}

// headerText is what git prints after the second @@, as one line a hunk may carry (at most maxDiffName characters, tabs allowed).
func headerText(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\t' || unicode.Is(unicode.Bidi_Control, r) {
			return -1
		}
		return r
	}, strings.TrimSpace(s))
	if utf8.RuneCountInString(s) > maxDiffName {
		s = string([]rune(s)[:maxDiffName])
	}
	return s
}

// A commit (#850): the same builder, one commit against its first parent. GitHub's `GET /repos/{repo}/commits/{sha}` lists the files as the
// pull request's endpoint does; a commit never changes, so its diff is kept once and has no versions.

// EmptyTreeSHA is git's empty tree: what a root commit, which has no parent, is compared with.
const EmptyTreeSHA = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

// SourceKindCommit is the source of a diff of one commit.
const SourceKindCommit = "commit"

// GitHubCommit is what the hub reads of a commit (GitHub's `GET /repos/{repo}/commits/{sha}`).
type GitHubCommit struct {
	Repo         string // acme/web-app, as the link spells it (GitHub's answer doesn't name it)
	SHA          string // the full sha, lower case
	ParentSHA    string // the first parent; empty for a root commit
	Title        string // the first line of the message
	ChangedFiles int    // how many files the commit changes, whether the hub got them all or not
}

// ParseGitHubCommit reads GitHub's answer for one commit of repo. changedFiles is how many files GitHub listed in all pages. A malformed
// answer is ErrGitHubAnswer.
func ParseGitHubCommit(repo string, body []byte, changedFiles int) (GitHubCommit, error) {
	var raw struct {
		SHA    string `json:"sha"`
		Commit struct {
			Message string `json:"message"`
		} `json:"commit"`
		Parents []struct {
			SHA string `json:"sha"`
		} `json:"parents"`
	}
	if err := json.Unmarshal(body, &raw); err != nil || !validRepoName(repo) {
		return GitHubCommit{}, ErrGitHubAnswer
	}
	c := GitHubCommit{Repo: repo, SHA: strings.ToLower(raw.SHA), Title: firstLine(raw.Commit.Message), ChangedFiles: changedFiles}
	if len(c.SHA) < 40 || !isHexSHA(c.SHA) {
		return GitHubCommit{}, ErrGitHubAnswer
	}
	if len(raw.Parents) > 0 {
		if c.ParentSHA = strings.ToLower(raw.Parents[0].SHA); !isHexSHA(c.ParentSHA) {
			return GitHubCommit{}, ErrGitHubAnswer
		}
	}
	return c, nil
}

func firstLine(message string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(message), "\n")
	return line
}

// CommitSourceKey is how the hub names a commit's diff: lower case, the repo and the full sha.
func CommitSourceKey(repo, sha string) string {
	return "commit:" + strings.ToLower(repo) + "@" + strings.ToLower(sha)
}

// BuildCommitDiff turns a commit and its files into a diff, as BuildPullRequestDiff does for a pull request: the base is the first parent
// (a root commit has the empty tree), the head the commit, and the artifact's name its first line.
func BuildCommitDiff(c GitHubCommit, files []GitHubFile, scan SecretScanner) GitHubDiff {
	base := c.ParentSHA
	if base == "" {
		base = EmptyTreeSHA
	}
	short := c.SHA[:7]
	return buildGitHubDiff(ghSource{
		diff:  DiffSource{Kind: SourceKindCommit, Repo: c.Repo},
		title: c.Title, baseSHA: base, headRef: short, headSHA: c.SHA, changed: c.ChangedFiles,
		filesURL: "https://github.com/" + c.Repo + "/commit/" + c.SHA,
		name:     func(title string) string { return commitDiffName(title, c.Repo, short) },
		key:      CommitSourceKey(c.Repo, c.SHA),
	}, files, scan)
}

// commitDiffName is the artifact's name: the commit's first line in 80 characters, or where the commit is when the line is empty or was
// left out.
func commitDiffName(title, repo, short string) string {
	if title == "" {
		return repo + "@" + short
	}
	if utf8.RuneCountInString(title) > MaxNameRunes {
		title = string([]rune(title)[:MaxNameRunes-1]) + "…"
	}
	return title
}
