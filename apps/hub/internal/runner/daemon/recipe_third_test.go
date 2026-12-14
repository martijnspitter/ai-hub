package daemon

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// fakeResult is a third harness's reader: it counts bytes as "tokens" and reports one denied command.
type fakeResult struct{ n int }

func (f *fakeResult) Write(p []byte) (int, error) { f.n += len(p); return len(p), nil }
func (f *fakeResult) Usage() Usage                { n := f.n; return Usage{Model: "fake-model", InputTokens: &n} }
func (f *fakeResult) Denials() []string           { return []string{"Bash: make"} }

// A harness is added by writing its recipe: isolation (domains, home, secrets) and result reading come from the recipe,
// with no edit to the sandbox or the turn code (ADR-0029).
func TestThirdRecipeNeedsNoOtherFile(t *testing.T) {
	t.Parallel()
	r := Recipe{
		Harness: "fakeharness", Bin: "sh", ReadResult: func() ResultReader { return &fakeResult{} },
		Isolation: IsolationRecipe{
			Domains: []string{"models.fake.test"},
			DropEnv: []string{"FAKE_TOKEN"},
			Prepare: func(c IsolationContext) (IsolatedHarness, error) {
				return IsolatedHarness{Env: []string{"FAKE_HOME=" + filepath.Join(c.Home, "fake")}, Secrets: []string{"FAKE_TOKEN=fake-value-for-a-test"}}, nil
			},
		},
	}
	root := t.TempDir()
	d := New(Config{
		Recipe: r, Server: "https://hub.acme.test", TokenFile: "/run/agent-token", Isolation: IsolationNono,
		Env: append(os.Environ(), "FAKE_TOKEN=daemon-value"), SandboxRoot: root,
	})
	if _, err := os.Stat("/usr/bin/env"); err != nil {
		t.Skip("no /usr/bin/env")
	}
	plan, err := d.planSandbox(execTurn{mode: client.WakeModeTalk, dir: t.TempDir()}, filepath.Join(root, "fakeharness"))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(plan.domains, "models.fake.test") {
		t.Fatalf("domains = %v", plan.domains)
	}
	if _, argv, env, cleanup, err := d.isolate(execTurn{mode: client.WakeModeTalk, dir: t.TempDir()}, nil, nil); err != nil {
		if !strings.Contains(err.Error(), "nono") { // nono may not be installed here: the recipe's part ran before it
			t.Fatal(err)
		}
	} else {
		defer cleanup()
		if slices.ContainsFunc(env, func(kv string) bool { return strings.HasPrefix(kv, "FAKE_TOKEN=") }) {
			t.Fatalf("the harness's credential reached the sandbox program's environment: %v", env)
		}
		if !slices.ContainsFunc(argv, func(a string) bool { return strings.HasPrefix(a, "FAKE_HOME=") }) {
			t.Fatalf("argv has no FAKE_HOME: %v", argv)
		}
		for _, a := range argv {
			if strings.Contains(a, "fake-value-for-a-test") {
				t.Fatal("a secret is in an argument")
			}
		}
	}
	rr := r.readResult()
	_, _ = rr.Write([]byte("abc"))
	if u := rr.Usage(); u.Model != "fake-model" || *u.InputTokens != 3 || len(rr.Denials()) != 1 {
		t.Fatalf("result = %+v %v", u, rr.Denials())
	}
	if u := (Recipe{}).readResult().Usage(); u.Model != "" || u.CostUSD != nil {
		t.Fatal("a recipe without ReadResult reports nothing")
	}
}
