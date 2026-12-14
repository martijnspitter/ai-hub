package daemon

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// A model credential never travels in a process's arguments, where any process on the machine could read it: it goes
// to the sandboxed harness through a file only the owner can read, which is gone after the turn.
func TestIsolatedCredentialsNeverAppearInArguments(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "nono"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	const secret = "fake-credential-for-a-test"
	root := t.TempDir()
	d := New(Config{
		Recipe: claudeRecipeWithBin("sh"), Server: "https://hub.acme.test", TokenFile: "/run/agent-token",
		Isolation: IsolationNono, ClaudeCredential: "CLAUDE_CODE_OAUTH_TOKEN=" + secret, Env: os.Environ(), SandboxRoot: root,
	})
	name, argv, env, cleanup, err := d.isolate(execTurn{mode: client.WakeModeTalk, dir: t.TempDir()}, []string{"-p", "hello"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(name, secret) || slices.ContainsFunc(argv, func(a string) bool { return strings.Contains(a, secret) }) {
		t.Fatalf("the credential is in the arguments: %v", argv)
	}
	if slices.ContainsFunc(env, func(kv string) bool { return strings.Contains(kv, secret) }) {
		t.Fatalf("the credential is in the sandbox program's environment")
	}
	files, _ := filepath.Glob(filepath.Join(root, "claude-code", "tmp", "secrets-*.env"))
	if len(files) != 1 {
		t.Fatalf("want one secret file, got %v", files)
	}
	info, err := os.Stat(files[0])
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("secret file mode: %v %v", info, err)
	}
	if raw, _ := os.ReadFile(files[0]); !strings.Contains(string(raw), "CLAUDE_CODE_OAUTH_TOKEN='"+secret+"'") {
		t.Fatalf("the secret file doesn't hold the credential")
	}
	cleanup()
	if _, err := os.Stat(files[0]); !os.IsNotExist(err) {
		t.Fatalf("the secret file outlived the turn: %v", err)
	}
}

// Inside a real nono sandbox, the harness gets the credential from the file and the file is gone by then.
func TestIsolatedCredentialReachesTheHarnessInsideNono(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("nono"); err != nil {
		t.Skip("nono isn't installed")
	}
	harness := filepath.Join(t.TempDir(), "fake-claude")
	script := "#!/bin/sh\necho \"token=$CLAUDE_CODE_OAUTH_TOKEN\"\nls \"$TMPDIR\" | grep -c secrets- || true\n"
	if err := os.WriteFile(harness, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	d := New(Config{
		Recipe: claudeRecipeWithBin(harness), Server: "http://127.0.0.1:1", TokenFile: harness,
		Isolation: IsolationNono, ClaudeCredential: "CLAUDE_CODE_OAUTH_TOKEN=fake-credential-for-a-test", Env: os.Environ(), SandboxRoot: root,
	})
	dir := t.TempDir()
	name, argv, env, cleanup, err := d.isolate(execTurn{mode: client.WakeModeTalk, dir: dir}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	cmd := exec.CommandContext(t.Context(), name, argv...)
	cmd.Env, cmd.Dir = env, dir
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "token=fake-credential-for-a-test") || !strings.HasSuffix(strings.TrimSpace(string(out)), "0") {
		t.Fatalf("inside nono: %v\n%s\nargv: %q", err, out, argv)
	}
}

func claudeRecipeWithBin(bin string) Recipe {
	r := ClaudeCode
	r.Bin = bin
	return r
}
