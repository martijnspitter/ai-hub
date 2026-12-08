package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, root, name, body string) {
	t.Helper()
	p := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func expect(t *testing.T, got []string, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d findings %q, want %d %q", len(got), got, len(want), want)
	}
	for i, w := range want {
		if !strings.Contains(got[i], w) {
			t.Errorf("finding %d = %q, want it to contain %q", i, got[i], w)
		}
	}
}

func TestCheckLinks(t *testing.T) {
	root := t.TempDir()
	write(t, root, "docs/a.md", "x")
	write(t, root, "docs/real/file.go", "x")
	ok := "[a](a.md#top) [url](https://example.com/x) [anchor](#here) [root](/docs/a.md) `docs/real/file.go` `docs/real/file.go.Symbol`\n```\n[skip](nope.md)\n```\n"
	expect(t, checkLinks(root, "docs/b.md", ok))
	bad := "[gone](missing.md)\n`docs/real/removed.go`\n"
	expect(t, checkLinks(root, "docs/b.md", bad), `docs/b.md:1: link "missing.md"`, `docs/b.md:2: path "docs/real/removed.go"`)
}

func TestCheckOperations(t *testing.T) {
	spec := "operationId: post_message\n    operationId: get_thread\n"
	ops := parseOperations(spec)
	verbs := operationVerbs(ops)
	expect(t, checkOperations("d.md", "`post_message` `thread_id` `not_a_verb_name` `request_id`\n```\nget_gone\n```\n", ops, verbs))
	expect(t, checkOperations("d.md", "call `get_agent` and `post_message`\n", ops, verbs), `operation "get_agent"`)
}

func TestCheckMakeTargets(t *testing.T) {
	targets := parseMakeTargets(".PHONY: lint check\nlint: a\n\techo\nbuild-web:\n\techo\nGO := x\n")
	for _, n := range []string{"lint", "check", "build-web"} {
		if !targets[n] {
			t.Errorf("target %q not parsed", n)
		}
	}
	expect(t, checkMakeTargets("d.md", "Run `make lint` and make it work.\n```sh\n$ make build-web\n```\n", targets))
	expect(t, checkMakeTargets("d.md", "Run `make smoke`.\n```sh\nmake gone-target PKG=x\n```\n", targets),
		`make target "smoke"`, `make target "gone-target"`)
}

func TestCompareADRs(t *testing.T) {
	readme := "| [0001](0001-a.md) | A |\n| [0002](0002-b.md) | B |\n"
	expect(t, compareADRs(readme, []string{"0001-a.md", "0002-b.md"}))
	expect(t, compareADRs(readme, []string{"0001-a.md", "0003-c.md"}),
		"0003-c.md: ADR is not listed", "lists 0002-b.md, which has no file")
}

func TestAvoidedTerms(t *testing.T) {
	terms := parseAvoided("**Person**:\n_Avoid_: user, my bot, Knowledge Base\n")
	if len(terms) != 3 || terms[1] != "my bot" || terms[2] != "knowledge base" {
		t.Fatalf("terms = %q", terms)
	}
	src := "export const en = {\n\t\"a.ok\": \"Your agent\",\n\t\"a.long\":\n\t\t\"Ask the User\",\n\t\"a.bot\": \"Say hi to my bot\",\n}\n"
	strs := parseI18n(src)
	if len(strs) != 3 {
		t.Fatalf("parsed %q", strs)
	}
	expect(t, findAvoided(strs, terms, nil, "en.ts"), `"a.long" uses the avoided term "user"`, `"a.bot" uses the avoided term "my bot"`)
	expect(t, findAvoided(strs, terms, map[string]string{"user|a.long": "why", "my bot|a.bot": "why"}, "en.ts"))
}
