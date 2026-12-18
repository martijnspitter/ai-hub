package gitdiff

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

// Why a file is shown without its rows: the schema's collapsed reasons.
const (
	reasonExcluded  = "excluded"
	reasonLock      = "lock"
	reasonGenerated = "generated"
	reasonBinary    = "binary"
	reasonLarge     = "large"
)

// lockFiles are names a package manager writes; `*.lock` and `*.lockb` are collapsed too.
var lockFiles = map[string]bool{
	"package-lock.json": true, "npm-shrinkwrap.json": true, "pnpm-lock.yaml": true, "go.sum": true, "go.work.sum": true,
	"packages.lock.json": true, "gradle.lockfile": true, "Package.resolved": true, "deno.lock": true,
}

// generatedNames are file names of generated code and bundles.
var generatedNames = regexp.MustCompile(`(?i)(\.gen\.[a-z0-9]+|\.generated\.[a-z0-9]+|_generated\.[a-z0-9]+|_gen\.go|\.pb\.(go|cc|h)|_pb2(_grpc)?\.pyi?|\.g\.dart|\.min\.(js|css)|\.map)$`)

var generatedMarker = regexp.MustCompile(`@generated|Code generated .* DO NOT EDIT`)

func isLockFile(p string) bool {
	base := path.Base(p)
	return lockFiles[base] || strings.HasSuffix(base, ".lock") || strings.HasSuffix(base, ".lockb")
}

func isGeneratedName(p string) bool { return generatedNames.MatchString(path.Base(p)) }

// glob is one --exclude pattern. It reads like a .gitignore line: `*` stays inside a folder, `**` crosses them, `?` is one
// character, `[abc]` a set, a backslash makes the next character literal; a pattern with no slash matches a name at any
// depth; a leading `/` anchors it at the repository root; a pattern that names a folder takes everything under it.
type glob struct{ re *regexp.Regexp }

func newGlob(pattern string) (*glob, error) {
	p := strings.TrimPrefix(strings.TrimSpace(pattern), "./")
	if p == "" || p == "/" {
		return nil, fmt.Errorf("an empty pattern")
	}
	anchored := strings.HasPrefix(p, "/")
	p = strings.TrimSuffix(strings.TrimPrefix(p, "/"), "/")
	var b strings.Builder
	if !anchored && !strings.Contains(p, "/") {
		b.WriteString(`(?:.*/)?`)
	}
	if err := translate(&b, p); err != nil {
		return nil, err
	}
	b.WriteString(`(?:/.*)?`) // what is under a folder; nothing is under a file
	re, err := regexp.Compile("^" + b.String() + "$")
	if err != nil {
		return nil, fmt.Errorf("not a valid pattern: %w", err)
	}
	return &glob{re: re}, nil
}

func translate(b *strings.Builder, p string) error {
	for i := 0; i < len(p); i++ {
		switch c := p[i]; c {
		case '\\':
			if i+1 >= len(p) {
				return fmt.Errorf("ends with a backslash")
			}
			i++
			b.WriteString(regexp.QuoteMeta(string(p[i])))
		case '*':
			switch {
			case strings.HasPrefix(p[i:], "**/"):
				b.WriteString(`(?:.*/)?`)
				i += 2
			case strings.HasPrefix(p[i:], "**"):
				b.WriteString(`.*`)
				i++
			default:
				b.WriteString(`[^/]*`)
			}
		case '?':
			b.WriteString(`[^/]`)
		case '[':
			end := strings.IndexByte(p[i+1:], ']')
			if end <= 0 {
				return fmt.Errorf("has a [ with no closing ]")
			}
			set := p[i+1 : i+1+end]
			if strings.HasPrefix(set, "!") {
				set = "^" + set[1:]
			}
			b.WriteString("[" + strings.ReplaceAll(set, `\`, `\\`) + "]")
			i += end + 1
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	return nil
}

func (g *glob) matches(p string) bool { return p != "" && g.re.MatchString(p) }

// compileExcludes checks every pattern before anything runs, naming the one that is wrong.
func compileExcludes(patterns []string) ([]*glob, error) {
	globs := make([]*glob, 0, len(patterns))
	for _, p := range patterns {
		g, err := newGlob(p)
		if err != nil {
			return nil, usage(fmt.Sprintf("--exclude %q: %v", p, err), `a pattern reads like a .gitignore line: --exclude '**/*.gen.ts' --exclude 'docs/screenshots/'`)
		}
		globs = append(globs, g)
	}
	return globs, nil
}

// nameRule is the reason a file is collapsed by its name alone (so its rows needn't be held), or "".
func nameRule(excludes []*glob) func(p, old string) string {
	return func(p, old string) string {
		for _, g := range excludes {
			if g.matches(p) || g.matches(old) {
				return reasonExcluded
			}
		}
		switch {
		case isLockFile(p):
			return reasonLock
		case isGeneratedName(p):
			return reasonGenerated
		}
		return ""
	}
}

// hasGeneratedMarker looks at the first rows of a file that starts at its top (a new file, or a change at line 1) for the
// markers code generators write.
func hasGeneratedMarker(f *fileDiff) bool {
	if len(f.hunks) == 0 {
		return false
	}
	h := f.hunks[0]
	if h.OldStart > 1 && h.NewStart > 1 {
		return false
	}
	for i, l := range h.Lines {
		if i >= 10 {
			break
		}
		if generatedMarker.MatchString(l.S) {
			return true
		}
	}
	return false
}

// shellQuote writes p for a POSIX shell, inside single quotes.
func shellQuote(p string) string { return "'" + strings.ReplaceAll(p, "'", `'\''`) + "'" }

// ExcludeExample is the --exclude argument that leaves exactly the file p out: its glob characters escaped, in quotes.
func ExcludeExample(p string) string {
	return "--exclude " + shellQuote(strings.NewReplacer(`\`, `\\`, "*", `\*`, "?", `\?`, "[", `\[`).Replace(p))
}
