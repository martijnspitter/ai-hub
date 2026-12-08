// Command docscheck is the docs drift check behind `make lint-docs` (#438): it reads every tracked Markdown file and
// fails when a doc names something that no longer exists (a file, an operation, a make target, an ADR) or when UI copy
// uses a word GLOSSARY.md says to avoid. Run from the repository root; it only reads files.
//
// It is Go with the standard library only: the repo's tooling is Go and make, it needs no dependency, and the checkers
// are plain functions over strings so they are easy to unit test.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
)

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	findings, err := run(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
	for _, f := range findings {
		fmt.Println(f)
	}
	if len(findings) > 0 {
		fmt.Printf("\nlint-docs: %d finding(s)\n", len(findings))
		fmt.Println("hint: fix the doc, or (if the word is legitimate) add it to the allow-list in apps/hub/tools/docscheck/allow.go with a reason")
		os.Exit(1)
	}
}

func trackedMarkdown(root string) ([]string, error) {
	cmd := exec.Command("git", "-C", root, "ls-files", "*.md")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w", err)
	}
	var files []string
	for _, f := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if f != "" && !skipFile(f) {
			files = append(files, f)
		}
	}
	return files, nil
}

func run(root string) ([]string, error) {
	files, err := trackedMarkdown(root)
	if err != nil {
		return nil, err
	}
	var findings []string
	ctx, err := loadContext(root)
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		if fi, err := os.Lstat(root + "/" + f); err != nil || fi.Mode()&os.ModeSymlink != 0 {
			continue // deleted in the working tree, or a symlink (CLAUDE.md) to a file that is checked itself
		}
		b, err := os.ReadFile(root + "/" + f)
		if err != nil {
			continue
		}
		findings = append(findings, checkLinks(root, f, string(b))...)
		findings = append(findings, checkOperations(f, string(b), ctx.operations, ctx.verbs)...)
		findings = append(findings, checkMakeTargets(f, string(b), ctx.targets)...)
	}
	adr, err := checkADRs(root)
	if err != nil {
		return nil, err
	}
	findings = append(findings, adr...)
	avoid, err := checkAvoidedTerms(root)
	if err != nil {
		return nil, err
	}
	findings = append(findings, avoid...)
	sort.Strings(findings)
	return findings, nil
}
