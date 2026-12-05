package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeGH puts a `gh` on PATH that answers `gh issue view <n> …` from golden JSON (nothing else runs).
func fakeGH(t *testing.T, issues map[string]string) {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\n[ \"$1 $2\" = \"issue view\" ] || { echo \"unexpected: $*\" >&2; exit 2; }\ncase \"$3\" in\n"
	for n, js := range issues {
		file := filepath.Join(dir, "issue-"+n+".json")
		if err := os.WriteFile(file, []byte(js), 0o600); err != nil {
			t.Fatal(err)
		}
		script += n + ") cat '" + file + "';;\n"
	}
	script += "*) echo 'GraphQL: Could not resolve to an issue' >&2; exit 1;;\nesac\n"
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestImportGitHubMakesOneTaskPerIssue(t *testing.T) {
	fakeGH(t, map[string]string{
		"267": `{"number":267,"title":"Settings tabs","body":"Part 2.","url":"https://github.com/acme/web-app/issues/267","state":"OPEN","labels":[{"name":"area/web"},{"name":"bug"}]}`,
		"268": `{"number":268,"title":"ADR and prototypes","body":"Context\n\nBlocked by #267, #999\n","url":"https://github.com/acme/web-app/issues/268","state":"OPEN","labels":[]}`,
	})
	t.Setenv("HUB_CONFIG_DIR", t.TempDir())
	t.Setenv("HUB_SERVER", startHub(t))
	t.Setenv("HUB_TOKEN", "")
	t.Setenv("HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	agentToken := mintAgentToken(t)
	if code, _, errOut := run(t, "channels", "create", "queue"); code != ExitOK {
		t.Fatalf("channel: %s", errOut)
	}

	code, out, errOut := run(t, "task", "import-github", "--issue", "267", "--channel", "queue", "--label", "lane=web")
	if code != ExitOK || !strings.Contains(out, "Imported tsk_") || !strings.Contains(out, "Settings tabs") ||
		!strings.Contains(out, "refs: issue:acme/web-app#267") || !strings.Contains(out, "area=web, lane=web") {
		t.Fatalf("import: %d %q %q", code, out, errOut)
	}
	// Twice: the same task, no second one.
	if code, out, _ := run(t, "tasks", "import-github", "--issue", "267", "--channel", "#queue"); code != ExitOK || !strings.Contains(out, "Already imported as tsk_") {
		t.Fatalf("second import: %d %q", code, out)
	}
	if _, list, _ := run(t, "--json", "tasks", "--channel", "queue"); strings.Count(list, `"issue:acme/web-app#267"`) != 1 {
		t.Fatalf("one task expected: %s", list)
	}

	// A dependency named in the body becomes depends_on; an unknown one is noted.
	code, out, errOut = run(t, "tasks", "import-github", "--issue", "268", "--channel", "queue", "--label", "lane=backend")
	if code != ExitOK || !strings.Contains(out, "depends on: tsk_") || !strings.Contains(errOut, "#999 isn't a task in #queue yet") {
		t.Fatalf("import with a dependency: %d %q %q", code, out, errOut)
	}

	// The queue works for an agent: filter by lane, only ready tasks.
	t.Setenv("HUB_TOKEN", agentToken)
	if code, out, _ := run(t, "tasks", "claim", "--ready", "--channel", "queue", "--label", "lane=backend"); code != ExitOK || !strings.Contains(out, "No ready task.") {
		t.Fatalf("blocked backend task: %d %q", code, out)
	}
	code, out, errOut = run(t, "tasks", "claim", "--ready", "--channel", "queue", "--label", "lane=web")
	if code != ExitOK || !strings.Contains(out, "Settings tabs") {
		t.Fatalf("claim web: %d %q %q", code, out, errOut)
	}

	// Errors are actionable.
	if code, _, errOut := run(t, "tasks", "import-github", "--issue", "1", "--channel", "queue"); code != ExitUsage || !strings.Contains(errOut, "Could not resolve") {
		t.Fatalf("unknown issue: %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "tasks", "import-github", "--channel", "queue"); code != ExitUsage || !strings.Contains(errOut, "--issue") {
		t.Fatalf("no issue: %d %q", code, errOut)
	}
	t.Setenv("PATH", t.TempDir())
	if code, _, errOut := run(t, "tasks", "import-github", "--issue", "267", "--channel", "queue"); code != ExitUsage || !strings.Contains(errOut, "gh") || !strings.Contains(errOut, "hint:") {
		t.Fatalf("no gh: %d %q", code, errOut)
	}
}

func TestDependencyNumbers(t *testing.T) {
	got := dependencyNumbers("x\n- Depends on: #3, #4\n> blocked by #3\nsee #9")
	if len(got) != 2 || got[0] != 3 || got[1] != 4 {
		t.Fatalf("got %v", got)
	}
}
