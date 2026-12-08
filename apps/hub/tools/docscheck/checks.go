package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type docContext struct {
	operations map[string]bool
	verbs      map[string]bool
	targets    map[string]bool
}

var (
	opIDRe      = regexp.MustCompile(`(?m)^\s*operationId:\s*([A-Za-z0-9_]+)`)
	targetRe    = regexp.MustCompile(`(?m)^([A-Za-z0-9][A-Za-z0-9_.-]*)\s*:[^=]`)
	phonyRe     = regexp.MustCompile(`(?m)^\.PHONY:(.*)$`)
	linkRe      = regexp.MustCompile(`\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	codeSpanRe  = regexp.MustCompile("`([^`\n]+)`")
	snakeRe     = regexp.MustCompile(`^[a-z]+(_[a-z0-9]+)+$`)
	makeRe      = regexp.MustCompile(`\bmake ([a-z][a-z0-9-]*)`)
	pathRootRe  = regexp.MustCompile(`^(apps|packages|docs|skills|deploy|scripts|\.github|\.agents|\.claude)/[A-Za-z0-9_./-]+$`)
	adrLinkRe   = regexp.MustCompile(`\]\((\d{4}-[a-z0-9-]+\.md)\)`)
	adrFileRe   = regexp.MustCompile(`^\d{4}-.*\.md$`)
	avoidLineRe = regexp.MustCompile(`^_Avoid_:\s*(.+)$`)
	i18nValueRe = regexp.MustCompile(`^\s*(?:"([^"]+)":\s*)?"((?:[^"\\]|\\.)*)",?\s*$`)
	i18nKeyRe   = regexp.MustCompile(`^\s*"([^"]+)":\s*$`)
)

func loadContext(root string) (*docContext, error) {
	spec, err := os.ReadFile(filepath.Join(root, "packages/api/openapi.yaml"))
	if err != nil {
		return nil, err
	}
	mk, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		return nil, err
	}
	ops := parseOperations(string(spec))
	verbs := operationVerbs(ops)
	// The web's client-only commands (set_theme, dismiss_notice) share the one vocabulary (AGENTS.md rule 6): the
	// command files are named after them (`set-theme.command.ts`).
	cmds, _ := filepath.Glob(filepath.Join(root, "apps/web/src/features/*/commands/*.command.ts"))
	for _, f := range cmds {
		name := strings.TrimSuffix(filepath.Base(f), ".command.ts")
		ops[strings.ReplaceAll(name, "-", "_")] = true
	}
	return &docContext{
		operations: ops,
		verbs:      verbs,
		targets:    parseMakeTargets(string(mk)),
	}, nil
}

func parseOperations(spec string) map[string]bool {
	ops := map[string]bool{}
	for _, m := range opIDRe.FindAllStringSubmatch(spec, -1) {
		ops[m[1]] = true
	}
	return ops
}

// operationVerbs is the set of first words of the operationIds (get, post, list, …): a backticked name starting with
// one of them is judged to be an operation.
func operationVerbs(ops map[string]bool) map[string]bool {
	v := map[string]bool{}
	for op := range ops {
		if i := strings.Index(op, "_"); i > 0 {
			v[op[:i]] = true
		}
	}
	return v
}

func parseMakeTargets(mk string) map[string]bool {
	t := map[string]bool{}
	for _, m := range targetRe.FindAllStringSubmatch(mk, -1) {
		for _, name := range strings.Fields(m[1]) {
			t[name] = true
		}
	}
	for _, m := range phonyRe.FindAllStringSubmatch(mk, -1) {
		for _, name := range strings.Fields(m[1]) {
			t[name] = true
		}
	}
	return t
}

// segment is a line of a doc, with whether it sits inside a fenced code block.
type segment struct {
	n      int
	text   string
	inCode bool
}

func segments(doc string) []segment {
	var out []segment
	in := false
	for i, line := range strings.Split(doc, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			in = !in
			continue
		}
		out = append(out, segment{i + 1, line, in})
	}
	return out
}

func checkLinks(root, file, doc string) []string {
	var out []string
	dir := filepath.Dir(file)
	check := func(n int, target, kind string) {
		p := target
		if i := strings.IndexAny(p, "#?"); i >= 0 {
			p = p[:i]
		}
		if p == "" {
			return
		}
		var full string
		if strings.HasPrefix(p, "/") {
			full = filepath.Join(root, p)
		} else {
			full = filepath.Join(root, dir, p)
		}
		if _, err := os.Stat(full); err != nil {
			out = append(out, fmt.Sprintf("%s:%d: %s %q does not exist", file, n, kind, target))
		}
	}
	for _, s := range segments(doc) {
		if s.inCode {
			continue
		}
		for _, m := range linkRe.FindAllStringSubmatch(s.text, -1) {
			t := m[1]
			if strings.Contains(t, "://") || strings.HasPrefix(t, "mailto:") || strings.HasPrefix(t, "#") || strings.ContainsAny(t, "<>{}*") {
				continue
			}
			check(s.n, t, "link")
		}
		for _, m := range codeSpanRe.FindAllStringSubmatch(s.text, -1) {
			t := strings.TrimSuffix(m[1], "/")
			if pathRootRe.MatchString(t) && !strings.ContainsAny(t, "<>{}*…") {
				// A path in backticks is relative to the repo root.
				if pathFiles[file] == "" && !pathExists(root, t) {
					out = append(out, fmt.Sprintf("%s:%d: path %q does not exist", file, s.n, m[1]))
				}
			}
		}
	}
	return out
}

func checkOperations(file, doc string, ops, verbs map[string]bool) []string {
	var out []string
	for _, s := range segments(doc) {
		if s.inCode {
			continue
		}
		for _, m := range codeSpanRe.FindAllStringSubmatch(s.text, -1) {
			w := m[1]
			if !snakeRe.MatchString(w) || ops[w] || operationFiles[file] != "" || notOperations[w] != "" {
				continue
			}
			if verbs[w[:strings.Index(w, "_")]] {
				out = append(out, fmt.Sprintf("%s:%d: operation %q is not in packages/api/openapi.yaml", file, s.n, w))
			}
		}
	}
	return out
}

func checkMakeTargets(file, doc string, targets map[string]bool) []string {
	var out []string
	seen := func(n int, name string) {
		if !targets[name] && notMakeTargets[name] == "" {
			out = append(out, fmt.Sprintf("%s:%d: make target %q is not in the Makefile", file, n, name))
		}
	}
	for _, s := range segments(doc) {
		if s.inCode {
			t := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s.text), "$ "))
			if strings.HasPrefix(t, "make ") {
				if m := makeRe.FindStringSubmatch(t); m != nil {
					seen(s.n, m[1])
				}
			}
			continue
		}
		for _, m := range codeSpanRe.FindAllStringSubmatch(s.text, -1) {
			if strings.HasPrefix(m[1], "make ") {
				if mm := makeRe.FindStringSubmatch(m[1]); mm != nil {
					seen(s.n, mm[1])
				}
			}
		}
	}
	return out
}

func checkADRs(root string) ([]string, error) {
	dir := filepath.Join(root, "docs/adr")
	readme, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if adrFileRe.MatchString(e.Name()) {
			files = append(files, e.Name())
		}
	}
	return compareADRs(string(readme), files), nil
}

func compareADRs(readme string, files []string) []string {
	var out []string
	listed := map[string]bool{}
	for _, m := range adrLinkRe.FindAllStringSubmatch(readme, -1) {
		listed[m[1]] = true
	}
	have := map[string]bool{}
	for _, f := range files {
		have[f] = true
		if !listed[f] && !strings.HasPrefix(f, "0000-") {
			out = append(out, fmt.Sprintf("docs/adr/%s: ADR is not listed in docs/adr/README.md", f))
		}
	}
	for l := range listed {
		if !have[l] {
			out = append(out, fmt.Sprintf("docs/adr/README.md: lists %s, which has no file", l))
		}
	}
	return out
}

// parseAvoided returns the lower-cased terms of every `_Avoid_:` line.
func parseAvoided(glossary string) []string {
	var terms []string
	for _, line := range strings.Split(glossary, "\n") {
		if m := avoidLineRe.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			for _, t := range strings.Split(m[1], ",") {
				if t = strings.ToLower(strings.TrimSpace(t)); t != "" {
					terms = append(terms, t)
				}
			}
		}
	}
	return terms
}

type copyString struct{ key, text string }

// parseI18n returns the key/value pairs of a bundle file (`"key": "value"`, the value possibly on the next line).
func parseI18n(src string) []copyString {
	var out []copyString
	pending := ""
	for _, line := range strings.Split(src, "\n") {
		if m := i18nKeyRe.FindStringSubmatch(line); m != nil {
			pending = m[1]
			continue
		}
		m := i18nValueRe.FindStringSubmatch(line)
		if m == nil {
			pending = ""
			continue
		}
		key := m[1]
		if key == "" {
			key = pending
		}
		pending = ""
		if key != "" {
			out = append(out, copyString{key, m[2]})
		}
	}
	return out
}

func findAvoided(strs []copyString, terms []string, allowed map[string]string, file string) []string {
	var out []string
	for _, term := range terms {
		re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(term) + `\b`)
		for _, s := range strs {
			if re.MatchString(s.text) && allowedTerms[term] == "" && allowed[term+"|"+s.key] == "" {
				out = append(out, fmt.Sprintf("%s: %q uses the avoided term %q (GLOSSARY.md)", file, s.key, term))
			}
		}
	}
	return out
}

func checkAvoidedTerms(root string) ([]string, error) {
	g, err := os.ReadFile(filepath.Join(root, "GLOSSARY.md"))
	if err != nil {
		return nil, err
	}
	terms := parseAvoided(string(g))
	files, _ := filepath.Glob(filepath.Join(root, "apps/web/src/features/*/i18n/en.ts"))
	files = append(files, filepath.Join(root, "apps/web/src/core/i18n/en.ts"))
	sort.Strings(files)
	var out []string
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		rel, _ := filepath.Rel(root, f)
		out = append(out, findAvoided(parseI18n(string(b)), terms, avoidAllowed, rel)...)
	}
	return out, nil
}

var placeholderRe = regexp.MustCompile(`NNNN|X\.Y\.Z`)

// pathExists: a repo path named in prose exists, is gitignored build output (apps/web/screenshots/), is a template
// placeholder (NNNN-title.md), or is a Go symbol reference (`pkg/path.Symbol`) whose package path exists.
func pathExists(root, p string) bool {
	if placeholderRe.MatchString(p) {
		return true
	}
	if _, err := os.Stat(filepath.Join(root, p)); err == nil {
		return true
	}
	if i := strings.LastIndex(p, "."); i > 0 && i+1 < len(p) && p[i+1] >= 'A' && p[i+1] <= 'Z' && !strings.Contains(p[i:], "/") {
		if _, err := os.Stat(filepath.Join(root, p[:i])); err == nil {
			return true
		}
	}
	return exec.Command("git", "-C", root, "check-ignore", "-q", p+"/").Run() == nil
}
