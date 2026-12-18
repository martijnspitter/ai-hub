package gitdiff

import "testing"

func TestExcludePatternsReadLikeGitignoreLines(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		pattern string
		match   []string
		not     []string
	}{
		{"*.snap", []string{"a.snap", "src/deep/a.snap"}, []string{"a.snap.txt", "snap"}},
		{"docs/screenshots/", []string{"docs/screenshots/a.png", "docs/screenshots/x/y.png"}, []string{"docs/screenshot.png", "other/docs/screenshots/a.png"}},
		{"**/*.gen.ts", []string{"a.gen.ts", "web/api/a.gen.ts"}, []string{"a.gen.tsx"}},
		{"/Makefile", []string{"Makefile"}, []string{"sub/Makefile"}},
		{"src/*.go", []string{"src/a.go"}, []string{"src/x/a.go"}},
		{"src/**", []string{"src/a.go", "src/x/a.go"}, []string{"lib/a.go"}},
		{".env.example", []string{".env.example", "apps/web/.env.example"}, []string{".env"}},
		{"file?.txt", []string{"file1.txt"}, []string{"file12.txt", "file/.txt"}},
		{"[ab].txt", []string{"a.txt"}, []string{"c.txt"}},
		{`odd\*name.txt`, []string{"odd*name.txt"}, []string{"oddxname.txt"}},
		{"./vendor", []string{"vendor/x.go", "vendor"}, []string{"vendors/x.go"}},
	} {
		g, err := newGlob(tc.pattern)
		if err != nil {
			t.Errorf("%q: %v", tc.pattern, err)
			continue
		}
		for _, p := range tc.match {
			if !g.matches(p) {
				t.Errorf("%q should match %q", tc.pattern, p)
			}
		}
		for _, p := range tc.not {
			if g.matches(p) {
				t.Errorf("%q should not match %q", tc.pattern, p)
			}
		}
	}
	for _, bad := range []string{"", "/", "a[b", `a\`} {
		if _, err := newGlob(bad); err == nil {
			t.Errorf("%q is not a pattern", bad)
		}
	}
	if _, err := compileExcludes([]string{"ok", "a[b"}); err == nil {
		t.Error("one bad pattern refuses the lot")
	}
}

func TestTheExcludeExampleExcludesExactlyThatFile(t *testing.T) {
	t.Parallel()
	for _, p := range []string{"src/a.go", "weird [1] *.txt", "it's/here?.txt"} {
		ex := ExcludeExample(p)
		var pattern string
		switch p {
		case "src/a.go":
			pattern = "src/a.go"
		case "weird [1] *.txt":
			pattern = `weird \[1] \*.txt`
		default:
			pattern = `it's/here\?.txt`
		}
		g, err := newGlob(pattern)
		if err != nil || !g.matches(p) {
			t.Errorf("%s: the escaped pattern %q should match it (%v)", ex, pattern, err)
		}
	}
	if got := ExcludeExample("it's/a.go"); got != `--exclude 'it'\''s/a.go'` {
		t.Errorf("shell quoting: %s", got)
	}
}

func TestCollapseRulesByName(t *testing.T) {
	t.Parallel()
	rule := nameRule(nil)
	for p, want := range map[string]string{
		"pnpm-lock.yaml": "lock", "sub/package-lock.json": "lock", "Cargo.lock": "lock", "go.sum": "lock", "bun.lockb": "lock",
		"api/schema.gen.ts": "generated", "x/user.pb.go": "generated", "app.min.js": "generated", "a/b_pb2.py": "generated",
		"src/main.go": "", "README.md": "", "locksmith.go": "", "generator.go": "",
	} {
		if got := rule(p, ""); got != want {
			t.Errorf("%s: %q, want %q", p, got, want)
		}
	}
}

func TestRepoNameFromTheOriginAddress(t *testing.T) {
	t.Parallel()
	for remote, want := range map[string]string{
		"https://github.com/acme/web-app.git":               "acme/web-app",
		"https://anna:s3cret@github.com/acme/web-app":       "acme/web-app",
		"git@github.com:acme/web-app.git":                   "acme/web-app",
		"ssh://git@git.acme.test:2222/team/sub/web-app.git": "sub/web-app",
	} {
		r := newRepo(t)
		r.git("remote", "add", "origin", remote)
		c := &computer{g: git{dir: r.dir, env: testEnv()}, root: r.dir}
		got, _ := c.repoName(t.Context())
		if got != want {
			t.Errorf("%s: %q, want %q", remote, got, want)
		}
	}
}
