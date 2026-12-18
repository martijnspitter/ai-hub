// Package gitdiff computes a diff the way `hub diff post` posts it (ADR-0036, ADR-0039): it asks the local git program which files
// changed and what changed in them, collapses what a reviewer doesn't need (lock, generated and binary files, a file over the
// row limit, what --exclude names) and returns the document the hub stores (DiffContentV1). The hub computes nothing: it never
// has a checkout (ADR-0006). Only git is asked, so a file that .gitignore leaves out is never read.
package gitdiff

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// GH asks the GitHub CLI (`gh`) in dir; nil in Options means it isn't there.
type GH func(ctx context.Context, dir string, args ...string) ([]byte, error)

// Options say what to compare.
type Options struct {
	Dir     string                        // a folder inside the repository ("" is the current one)
	Env     []string                      // the environment git runs in (KEY=value)
	Kind    client.DiffSourceKind         // worktree, commit, range or pr
	Commit  string                        // for commit: the commit
	Range   string                        // for range: a..b (or a...b: from the merge base)
	PR      int                           // for pr: the pull request's number
	Base    string                        // the branch the work is compared with; default: the repository's default branch
	Exclude []string                      // globs of files whose content never leaves the machine
	Context int                           // rows of context around a change (0 to 10; the zero value is 0, callers default it to 3)
	Name    string                        // the author's title for the diff
	GH      GH                            // the GitHub CLI, for a pull request's base branch and title; nil: not there
	Notef   func(format string, a ...any) // tells the person something that isn't an error
}

// MaxContext is the most context rows the hub accepts.
const MaxContext = 10

// Computed is a diff and a name for the artifact that holds it.
type Computed struct {
	Content client.DiffContentV1
	Name    string // 1 to 80 characters, one line
}

type computer struct {
	Options
	g        git
	root     string
	excludes []*glob
	rule     func(path, oldPath string) string
}

// Compute asks git and builds the document. It reads no file itself.
func Compute(ctx context.Context, o Options) (*Computed, error) {
	if o.Context < 0 || o.Context > MaxContext {
		return nil, usage(fmt.Sprintf("--context %d: must be 0 to %d", o.Context, MaxContext), "--context 3 is what git uses by default")
	}
	excludes, err := compileExcludes(o.Exclude)
	if err != nil {
		return nil, err
	}
	dir := o.Dir
	if dir == "" {
		dir = "."
	}
	c := &computer{Options: o, g: git{dir: dir, env: o.Env}, excludes: excludes, rule: nameRule(excludes)}
	root, err := c.g.run(ctx, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	c.root, c.g.dir = root, root
	if c.Notef == nil {
		c.Notef = func(string, ...any) {}
	}
	var s *side
	switch o.Kind {
	case client.DiffSourceKind("worktree"):
		s, err = c.worktree(ctx)
	case client.DiffSourceKind("commit"):
		s, err = c.commit(ctx)
	case client.DiffSourceKind("range"):
		s, err = c.rangeOf(ctx)
	case client.DiffSourceKind("pr"):
		s, err = c.pullRequest(ctx)
	default:
		return nil, usage("no source to compare", "pass one of --worktree, --commit <sha>, --range <a>..<b>, --pr <n>")
	}
	if err != nil {
		return nil, err
	}
	return c.finish(ctx, s)
}

// side is what a source decided: the two ends, the title, and how to ask git for the files.
type side struct {
	source   client.DiffSource
	base     client.DiffRevision
	head     client.DiffRevision
	title    string
	fallback string // the artifact's name when there is no title
	files    []*fileDiff
}

func (c *computer) finish(ctx context.Context, s *side) (*Computed, error) {
	if len(s.files) == 0 {
		return nil, usage("nothing to post: no file changed", "compare something else (--commit, --range, --pr), or make a change first")
	}
	c.markGeneratedByAttributes(ctx, s)
	repo, err := c.repoName(ctx)
	if err == nil {
		s.source.Repo = &repo
	}
	files := make([]client.DiffFile, 0, len(s.files))
	for _, f := range s.files {
		files = append(files, c.fileOf(f))
	}
	sort.SliceStable(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	ctxLines := c.Context
	doc := client.DiffContentV1{
		Version: 1, Source: s.source, Base: s.base, Head: s.head, ContextLines: &ctxLines, Files: files, Stats: statsOf(files),
	}
	name := oneLine(c.Name, 80)
	title := name
	if title == "" {
		title = oneLine(s.title, 200)
		name = oneLine(s.title, 80)
	}
	if name == "" {
		name = oneLine(s.fallback, 80)
	}
	if title == "" {
		title = name // a diff always has a title to show
	}
	if title != "" {
		doc.Title = &title
	}
	return &Computed{Content: doc, Name: name}, nil
}

func statsOf(files []client.DiffFile) client.DiffStats {
	st := client.DiffStats{Files: len(files)}
	for _, f := range files {
		st.Additions += f.Additions
		st.Deletions += f.Deletions
		if f.Collapsed != nil {
			st.Collapsed++
		}
	}
	return st
}

// fileOf turns a parsed file into the document's file, collapsing it when a rule says so.
func (c *computer) fileOf(f *fileDiff) client.DiffFile {
	out := client.DiffFile{Path: f.path, Status: client.DiffFileStatus(f.status), Additions: f.adds, Deletions: f.dels, Hunks: []client.DiffHunk{}}
	if f.status == "R" && f.oldPath != "" {
		old := f.oldPath
		out.OldPath = &old
	}
	reason := f.skip
	if reason == "" {
		reason = c.rule(f.path, f.oldPath) // a file with no rows (a binary, a rename) never reached the stream's check
	}
	switch {
	case reason != "":
	case f.generated:
		reason = reasonGenerated
	case f.binary:
		reason = reasonBinary
	case f.overflow || f.longLine:
		reason = reasonLarge
	case hasGeneratedMarker(f):
		reason = reasonGenerated
	}
	if reason == "" {
		out.Hunks = f.hunks
		return out
	}
	col := client.DiffCollapsed{Reason: client.DiffCollapsedReason(reason)}
	if reason != reasonBinary {
		lines := f.adds + f.dels
		col.Lines = &lines
	}
	out.Collapsed = &col
	return out
}

// markGeneratedByAttributes marks files that .gitattributes calls generated (linguist-generated), asking git once.
// Best effort: an old git or an error leaves the other rules in charge.
func (c *computer) markGeneratedByAttributes(ctx context.Context, s *side) {
	var in bytes.Buffer
	byPath := map[string]*fileDiff{}
	for _, f := range s.files {
		if f.skip == "" && !f.binary && f.path != "" {
			in.WriteString(f.path)
			in.WriteByte(0)
			byPath[f.path] = f
		}
	}
	if len(byPath) == 0 {
		return
	}
	cmd := c.g.command(ctx, "check-attr", "-z", "--stdin", "linguist-generated")
	cmd.Stdin = &in
	out, err := cmd.Output()
	if err != nil {
		return
	}
	parts := bytes.Split(out, []byte{0}) // path, attribute, value, ...
	for i := 0; i+2 < len(parts); i += 3 {
		if v := string(parts[i+2]); v == "set" || v == "true" {
			if f := byPath[string(parts[i])]; f != nil {
				f.generated = true
			}
		}
	}
}

// oneLine is s as one line of at most max characters (a long one ends in …), or "" when it has nothing to show.
func oneLine(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return ' '
		}
		return r
	}, strings.ToValidUTF8(s, "\uFFFD"))
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > max {
		s = string([]rune(s)[:max-1]) + "…"
	}
	return s
}

// repoName is `owner/name` from the origin remote's address, else the folder's name. Credentials in a remote's address
// are never kept: only its path is.
func (c *computer) repoName(ctx context.Context) (string, error) {
	remote, err := c.g.run(ctx, "remote", "get-url", "origin")
	if err != nil || remote == "" {
		return oneLine(filepath.Base(c.root), 200), nil
	}
	p := remote
	if u, perr := url.Parse(remote); perr == nil && u.Host != "" {
		p = u.Path
	} else if i := strings.Index(remote, ":"); i > 0 && !strings.Contains(remote[:i], "/") { // git@github.com:acme/web-app.git
		p = remote[i+1:]
	}
	p = strings.TrimSuffix(strings.Trim(p, "/"), ".git")
	parts := strings.Split(p, "/")
	var name string
	switch {
	case len(parts) >= 2 && (strings.Contains(remote, "://") || strings.Contains(remote, "@")):
		name = strings.Join(parts[len(parts)-2:], "/")
	default:
		name = parts[len(parts)-1]
	}
	if name = oneLine(name, 200); name == "" {
		name = oneLine(filepath.Base(c.root), 200)
	}
	return name, nil
}

// patch runs git diff with the pinned flags and parses what it prints.
func (c *computer) patch(ctx context.Context, ok []int, args ...string) ([]*fileDiff, error) {
	full := append([]string{"diff", "--no-color", "--no-ext-diff", "--no-textconv", "-M", fmt.Sprintf("-U%d", c.Context), "--src-prefix=a/", "--dst-prefix=b/"}, args...)
	var files []*fileDiff
	err := c.g.stream(ctx, ok, func(r io.Reader) (err error) {
		files, err = parsePatch(r, c.rule)
		return err
	}, full...)
	return files, err
}

// resolve is the commit a name points to.
func (c *computer) resolve(ctx context.Context, ref, what string) (string, error) {
	if ref == "" || strings.HasPrefix(ref, "-") {
		return "", usage(fmt.Sprintf("%q is not a %s", ref, what), "name a commit: a sha, a branch or a tag")
	}
	sha, err := c.g.run(ctx, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
	if err != nil || sha == "" {
		return "", &Error{Code: NotFound, Msg: fmt.Sprintf("no commit %q in this repository", ref), Hint: "check the name with git log, or fetch it first"}
	}
	return sha, nil
}

func (c *computer) mergeBase(ctx context.Context, a, b string) (string, error) {
	sha, err := c.g.run(ctx, "merge-base", a, b)
	if err != nil || sha == "" {
		return "", usage(fmt.Sprintf("%s and %s have no common ancestor", short(a), short(b)), "compare two histories that meet, or use --range a..b for the two commits themselves")
	}
	return sha, nil
}

// defaultBranch is the branch work is compared with: --base, else what origin says its default is, else main or master.
// ref is how git names it; name is how the document shows it.
func (c *computer) defaultBranch(ctx context.Context) (ref, name string, err error) {
	if c.Base != "" {
		if _, err := c.resolve(ctx, c.Base, "base branch"); err != nil {
			return "", "", err
		}
		return c.Base, c.Base, nil
	}
	candidates := []string{}
	if sym, err := c.g.run(ctx, "symbolic-ref", "--short", "-q", "refs/remotes/origin/HEAD"); err == nil && sym != "" {
		candidates = append(candidates, sym)
	}
	candidates = append(candidates, "origin/main", "origin/master", "main", "master")
	for _, cand := range candidates {
		if _, err := c.g.run(ctx, "rev-parse", "--verify", "--quiet", cand+"^{commit}"); err == nil {
			return cand, strings.TrimPrefix(cand, "origin/"), nil
		}
	}
	return "", "", usage("cannot tell this repository's default branch", "name the branch to compare with: hub diff post … --base main")
}

// currentBranch is the checked-out branch, or "" on a detached head.
func (c *computer) currentBranch(ctx context.Context) string {
	b, _ := c.g.run(ctx, "symbolic-ref", "--short", "-q", "HEAD")
	return b
}

func short(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}

// dirty is whether a tracked file differs from HEAD (staged or not): what a diff of commits leaves out.
func (c *computer) dirty(ctx context.Context) bool {
	out, err := c.g.run(ctx, "status", "--porcelain", "--untracked-files=no")
	return err == nil && out != ""
}

// refuseDirtyHead stops a diff of commits that ends at the checked-out commit while the tree has changes of its own:
// the person most likely means the changes, and the document would leave them out and say nothing.
func (c *computer) refuseDirtyHead(ctx context.Context, head string) error {
	cur, err := c.g.run(ctx, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	if err != nil || cur != head || !c.dirty(ctx) {
		return nil
	}
	return usage("this checkout has uncommitted changes, which a diff of commits leaves out",
		"use --worktree to include them, or commit (or stash) them first")
}

func refName(arg, sha string) *string {
	if arg == "" || strings.HasPrefix(sha, strings.ToLower(arg)) || arg == "HEAD" {
		return nil
	}
	return &arg
}

func (c *computer) worktree(ctx context.Context) (*side, error) {
	baseRef, baseName, err := c.defaultBranch(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := c.g.run(ctx, "rev-parse", "--verify", "--quiet", "HEAD^{commit}"); err != nil {
		return nil, usage("this repository has no commit yet", "commit once, so there is something to compare with")
	}
	baseSHA, err := c.mergeBase(ctx, "HEAD", baseRef)
	if err != nil {
		return nil, err
	}
	files, err := c.patch(ctx, nil, baseSHA, "--")
	if err != nil {
		return nil, err
	}
	untracked, err := c.untracked(ctx)
	if err != nil {
		return nil, err
	}
	files = append(files, untracked...)
	branch := c.currentBranch(ctx)
	wt := branch
	if wt == "" {
		wt = filepath.Base(c.root)
	}
	headRef := branch
	s := &side{
		source:   client.DiffSource{Kind: "worktree", Worktree: &wt},
		base:     client.DiffRevision{Ref: &baseName, Sha: &baseSHA},
		head:     client.DiffRevision{Dirty: ptr(true)},
		fallback: "Changes in " + wt, files: files,
	}
	if headRef != "" {
		s.head.Ref = &headRef
	}
	return s, nil
}

// untracked diffs every file that is new and not ignored against nothing. The list is git's (--exclude-standard honours
// .gitignore, .git/info/exclude and the user's global ignore file): the disk is never walked.
func (c *computer) untracked(ctx context.Context) ([]*fileDiff, error) {
	out, err := c.g.runRaw(ctx, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	var files []*fileDiff
	for _, p := range strings.Split(string(out), "\x00") {
		if p == "" || strings.HasSuffix(p, "/") { // a folder git lists as a whole is a repository of its own
			continue
		}
		got, err := c.patch(ctx, []int{1}, "--no-index", "--", "/dev/null", p)
		if err != nil {
			return nil, err
		}
		for _, f := range got {
			f.path, f.oldPath, f.status = path.Clean(p), "", "A"
		}
		if len(got) == 0 { // git prints nothing for an empty file against nothing: it is still a new file
			got = []*fileDiff{{path: path.Clean(p), status: "A"}}
		}
		files = append(files, got...)
	}
	return files, nil
}

func (c *computer) commit(ctx context.Context) (*side, error) {
	head, err := c.resolve(ctx, c.Commit, "commit")
	if err != nil {
		return nil, err
	}
	if err := c.refuseDirtyHead(ctx, head); err != nil {
		return nil, err
	}
	base, err := c.g.run(ctx, "rev-parse", "--verify", "--quiet", head+"^1")
	if err != nil || base == "" { // the first commit: its parent is the empty tree
		if base, err = c.g.run(ctx, "hash-object", "-t", "tree", "--stdin"); err != nil {
			return nil, err
		}
	}
	files, err := c.patch(ctx, nil, base, head, "--")
	if err != nil {
		return nil, err
	}
	subject, _ := c.g.run(ctx, "log", "-1", "--format=%s", head)
	return &side{
		source: client.DiffSource{Kind: "commit"}, base: client.DiffRevision{Sha: &base}, head: client.DiffRevision{Ref: refName(c.Commit, head), Sha: &head},
		title: subject, fallback: "Commit " + short(head), files: files,
	}, nil
}

func (c *computer) rangeOf(ctx context.Context) (*side, error) {
	left, right, threeDots := splitRange(c.Range)
	if left == "" && right == "" {
		return nil, usage(fmt.Sprintf("--range %q is not a range", c.Range), "write it as <a>..<b> (two commits, branches or tags), or <a>...<b> from where they diverged")
	}
	if left == "" {
		left = "HEAD"
	}
	if right == "" {
		right = "HEAD"
	}
	headSHA, err := c.resolve(ctx, right, "commit")
	if err != nil {
		return nil, err
	}
	baseSHA, err := c.resolve(ctx, left, "commit")
	if err != nil {
		return nil, err
	}
	if threeDots {
		if baseSHA, err = c.mergeBase(ctx, baseSHA, headSHA); err != nil {
			return nil, err
		}
	}
	if err := c.refuseDirtyHead(ctx, headSHA); err != nil {
		return nil, err
	}
	files, err := c.patch(ctx, nil, baseSHA, headSHA, "--")
	if err != nil {
		return nil, err
	}
	return &side{
		source: client.DiffSource{Kind: "range"},
		base:   client.DiffRevision{Ref: refName(left, baseSHA), Sha: &baseSHA}, head: client.DiffRevision{Ref: refName(right, headSHA), Sha: &headSHA},
		fallback: c.Range, files: files,
	}, nil
}

// splitRange reads `a..b` and `a...b`; either side may be empty (HEAD).
func splitRange(r string) (left, right string, threeDots bool) {
	if i := strings.Index(r, "..."); i >= 0 {
		return r[:i], r[i+3:], true
	}
	if i := strings.Index(r, ".."); i >= 0 {
		return r[:i], r[i+2:], false
	}
	return "", "", false
}

func ptr[T any](v T) *T { return &v }

// Marshal writes the document as the hub takes it (compact, no HTML escaping) and checks it against the hub's limits first,
// so that an over-sized diff is explained here, with the files that cost the most, before anything is uploaded.
func Marshal(doc client.DiffContentV1) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(doc); err != nil {
		return "", err
	}
	out := strings.TrimRight(buf.String(), "\n")
	if err := checkLimits(doc, len(out)); err != nil {
		return "", err
	}
	return out, nil
}
