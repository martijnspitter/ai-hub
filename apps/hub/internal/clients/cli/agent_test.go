package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// TestMain points the whole package at a scratch config dir, so no test can reach the real keychain or the owner's
// credentials: with HUB_CONFIG_DIR set, `hub login` uses the file store. Tests that sign in set their own.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "hub-cli-test-")
	if err != nil {
		panic(err)
	}
	testEnvs.root = dir
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// testSystem never touches the OS keychain; interactive says whether stdin counts as a person's terminal.
func testSystem(t *testing.T, interactive bool) system {
	return system{
		getenv:  getenvFor(t),
		environ: environFor(t),
		run: func(context.Context, string, string, ...string) ([]byte, error) {
			panic("tests must not run keychain tools")
		},
		interactive: func(io.Reader) bool { return interactive },
		versions:    builtVersions,
		// Short waits: the tests restart hubs and approve logins, and shouldn't wait real seconds for it.
		reconnectMin: 20 * time.Millisecond,
		loginPoll:    10 * time.Millisecond,
	}
}

// runAtTerminal runs a command as if the person typed answer at a terminal.
func runAtTerminal(t *testing.T, answer string, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := runWith(context.Background(), testSystem(t, true), args, strings.NewReader(answer), &out, &errOut)
	return code, out.String(), errOut.String()
}

// mintAgentToken issues an agent token as the signed-in person, confirming at the "terminal".
func mintAgentToken(t *testing.T) string {
	t.Helper()
	code, out, errOut := runAtTerminal(t, "yes\n", "agent", "token", "--name", "test agent")
	token := strings.TrimSpace(out)
	if code != ExitOK || !strings.HasPrefix(token, "hubt_") || strings.Contains(token, "\n") {
		t.Fatalf("hub agent token: %d %q %q", code, out, errOut)
	}
	return token
}

func TestAgentTokensAreOwnerOnlyAndConfirmedAtATerminal(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	setenv(t, "HUB_CONFIG_DIR", dir)
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}

	// An agent's tool shell is no terminal: refused before anything reaches the hub.
	if code, out, errOut := run(t, "agent", "token"); code != ExitForbidden || out != "" || !strings.Contains(errOut, "owner-only") ||
		!strings.Contains(errOut, "hint:") {
		t.Fatalf("agent token without a terminal: %d %q %q", code, out, errOut)
	}
	if code, out, errOut := runAtTerminal(t, "no\n", "agent", "token"); code != ExitError || out != "" || !strings.Contains(errOut, "cancelled") {
		t.Fatalf("agent token, declined: %d %q %q", code, out, errOut)
	}
	// Confirmed: only the token goes to stdout, so HUB_TOKEN=$(hub agent token) works.
	code, out, errOut := runAtTerminal(t, "yes\n", "agent", "token", "--name", "pi")
	token := strings.TrimSpace(out)
	if code != ExitOK || !strings.HasPrefix(token, "hubt_") || strings.Count(out, "\n") != 1 ||
		!strings.Contains(errOut, "Type yes to confirm") || !strings.Contains(errOut, "hub tokens revoke tok_") {
		t.Fatalf("agent token: %d %q %q", code, out, errOut)
	}

	setenv(t, "HUB_TOKEN", token)
	setenv(t, "HUB_HARNESS", "pi")
	if code, out, _ := run(t, "whoami"); code != ExitOK || !strings.Contains(out, "acting as Anna's agent (@anna/agent), on behalf of Anna") ||
		!strings.Contains(out, "via agent token · pi") {
		t.Fatalf("whoami with the agent token: %d %q", code, out)
	}
	// The agent token can't mint more, even with someone at the terminal: the hub refuses.
	if code, out, errOut := runAtTerminal(t, "yes\n", "agent", "token"); code != ExitForbidden || out != "" || !strings.Contains(errOut, "person_only") {
		t.Fatalf("agent token with an agent token: %d %q %q", code, out, errOut)
	}
	if code, _, errOut := run(t, "tokens"); code != ExitForbidden || !strings.Contains(errOut, "person_only") {
		t.Fatalf("tokens with an agent token: %d %q", code, errOut)
	}
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_HARNESS", "")

	// Minted once into a file only the person can read, for HUB_TOKEN_FILE.
	file := filepath.Join(dir, "agent-token")
	if code, out, errOut := runAtTerminal(t, "yes\n", "agent", "token", "--name", "pi file", "--out", file); code != ExitOK ||
		strings.Contains(out, "hubt_") || !strings.Contains(out, "HUB_TOKEN_FILE="+file) {
		t.Fatalf("agent token --out: %d %q %q", code, out, errOut)
	}
	info, err := os.Stat(file)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("token file: %v %v", err, info)
	}
	setenv(t, "HUB_TOKEN_FILE", file)
	if code, out, _ := run(t, "whoami", "--json"); code != ExitOK || !strings.Contains(out, `"handle":"anna/agent"`) {
		t.Fatalf("whoami with HUB_TOKEN_FILE: %d %q", code, out)
	}
	setenv(t, "HUB_TOKEN_FILE", "")

	code, out, _ = run(t, "tokens", "--json")
	var tokens []struct {
		ID      string `json:"id"`
		Kind    string `json:"kind"`
		Name    string `json:"name"`
		Current bool   `json:"current"`
	}
	if code != ExitOK || json.Unmarshal([]byte(out), &tokens) != nil || len(tokens) != 3 || tokens[0].Kind != "person" || !tokens[0].Current ||
		tokens[2].Name != "pi file" || tokens[2].Kind != "agent" {
		t.Fatalf("tokens --json: %d %q", code, out)
	}
	if code, out, _ := run(t, "tokens"); code != ExitOK || !strings.Contains(out, "* "+tokens[0].ID) || !strings.Contains(out, "pi file") {
		t.Fatalf("tokens: %d %q", code, out)
	}

	if code, _, errOut := run(t, "tokens", "revoke", tokens[2].ID); code != ExitForbidden || !strings.Contains(errOut, "owner-only") {
		t.Fatalf("revoke without a terminal: %d %q", code, errOut)
	}
	if code, out, errOut := runAtTerminal(t, "yes\n", "tokens", "revoke", tokens[2].ID); code != ExitOK || !strings.Contains(out, "Revoked") {
		t.Fatalf("revoke: %d %q %q", code, out, errOut)
	}
	setenv(t, "HUB_TOKEN_FILE", file)
	if code, _, _ := run(t, "whoami"); code != ExitUnauthenticated {
		t.Fatalf("whoami with a revoked agent token: %d", code)
	}
}

func TestActingAsSomeoneElseWasRemoved(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := run(t, "whoami", "--as", "agent"); code != ExitUsage || !strings.Contains(errOut, "unknown flag") {
		t.Fatalf("--as: %d %q", code, errOut)
	}
	// An agent following old instructions would act as its owner: refuse instead.
	setenv(t, "HUB_AS", "agent")
	if code, _, errOut := run(t, "whoami"); code != ExitUsage || !strings.Contains(errOut, "HUB_AS") || !strings.Contains(errOut, "HUB_TOKEN") {
		t.Fatalf("HUB_AS: %d %q", code, errOut)
	}
}

// Profiles (#172): the owner writes, everyone finds, the agent reads but can't write its own.
func TestAgentProfilesAreFoundWithHubAgents(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	agentToken := mintAgentToken(t)
	if code, _, errOut := run(t, "agent", "profile", "set", "--tags", "api"); code != ExitForbidden || !strings.Contains(errOut, "owner-only") {
		t.Fatalf("profile set without a terminal: %d %s", code, errOut)
	}
	if code, _, errOut := runAtTerminal(t, "yes\n", "agent", "profile", "set"); code != ExitUsage {
		t.Fatalf("profile set with nothing to change: %d %s", code, errOut)
	}
	code, out, errOut := runAtTerminal(t, "yes\n", "agent", "profile", "set", "--description", "Backend", "--tags", "Payments,api", "--expertise", "Billing")
	if code != ExitOK || !strings.Contains(out, "about:      Backend") || !strings.Contains(out, "api, payments") || !strings.Contains(out, "on behalf of Anna") {
		t.Fatalf("hub agent profile set: %d %s %s", code, out, errOut)
	}
	// The agent finds the expert, reads its own profile, and can't change it.
	setenv(t, "HUB_TOKEN", agentToken)
	if code, out, _ := run(t, "agents", "--expertise", "payments"); code != ExitOK || !strings.Contains(out, "Anna's agent") || !strings.Contains(out, "Billing") {
		t.Fatalf("hub agents --expertise: %d %s", code, out)
	}
	if code, out, _ := run(t, "agents", "--repo", "acme/api"); code != ExitOK || !strings.Contains(out, "No agents match") {
		t.Fatalf("hub agents --repo: %d %s", code, out)
	}
	if code, out, _ := run(t, "agent", "profile"); code != ExitOK || !strings.Contains(out, "Backend") {
		t.Fatalf("hub agent profile: %d %s", code, out)
	}
	if code, _, errOut := runAtTerminal(t, "yes\n", "agent", "profile", "set", "--description", "me"); code != ExitForbidden || !strings.Contains(errOut, "person_only") {
		t.Fatalf("the agent changing its profile: %d %s", code, errOut)
	}
}

// Memory (#84): the owner and the agent write the same memory with hub memory.
func TestHubMemoryIsSharedByTheOwnerAndTheAgent(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	agentToken := mintAgentToken(t)
	if code, out, _ := run(t, "memory"); code != ExitOK || !strings.Contains(out, "Nothing remembered yet") {
		t.Fatalf("hub memory when empty: %d %s", code, out)
	}
	if code, out, errOut := run(t, "memory", "add", "Anna prefers short answers"); code != ExitOK || !strings.Contains(out, "Remembered as mem_") {
		t.Fatalf("hub memory add as the owner: %d %s %s", code, out, errOut)
	}
	setenv(t, "HUB_TOKEN", agentToken)
	if code, out, errOut := run(t, "memory", "add", "The deploy runs from the ops channel"); code != ExitOK {
		t.Fatalf("hub memory add as the agent: %d %s %s", code, out, errOut)
	}
	code, out, _ := run(t, "memory")
	if code != ExitOK || !strings.Contains(out, "Anna prefers short answers") || !strings.Contains(out, "The deploy runs from the ops channel") || !strings.Contains(out, "Anna's agent") {
		t.Fatalf("hub memory as the agent: %d %s", code, out)
	}
	_, jsonOut, _ := run(t, "--json", "memory")
	found := regexp.MustCompile(`"id":"(mem_[^"]+)"`).FindStringSubmatch(jsonOut)
	if found == nil {
		t.Fatalf("hub memory --json has no entry: %s", jsonOut)
	}
	id := found[1]
	if code, out, errOut := run(t, "memory", "edit", id, "Anna prefers short answers and early reviews"); code != ExitOK || !strings.Contains(out, "version 2") {
		t.Fatalf("hub memory edit: %d %s %s", code, out, errOut)
	}
	if code, _, errOut := run(t, "memory", "edit", id, "stale", "--if-match", "1"); code != ExitConflict {
		t.Fatalf("a stale hub memory edit: %d %s", code, errOut)
	}
	if code, out, errOut := run(t, "memory", "rm", id); code != ExitOK || !strings.Contains(out, "Removed") {
		t.Fatalf("hub memory rm: %d %s %s", code, out, errOut)
	}
	if code, out, _ := run(t, "memory"); code != ExitOK || strings.Contains(out, "early reviews") {
		t.Fatalf("hub memory after rm: %d %s", code, out)
	}
	if code, _, _ := run(t, "memory", "rm", id); code != ExitNotFound {
		t.Fatalf("removing a removed entry: %d", code)
	}
}

// Repos (#291): a preferred repo, a channel's and a thread's are remotes a runner reported, never paths.
func TestReposOfProfilesChannelsAndThreadsThroughTheCLI(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	if code, out, errOut := run(t, "channels", "create", "dev"); code != ExitOK {
		t.Fatalf("channels create: %d %s %s", code, out, errOut)
	}
	for _, repo := range []string{"/Users/anna/src/web-app", "github.com/acme/unknown"} {
		want := "invalid_repo"
		if strings.HasPrefix(repo, "github") {
			want = "unknown_repo"
		}
		for _, args := range [][]string{
			{"post", "dev", "hello", "--repo", repo},
			{"channels", "create", "api", "--repo", repo},
			{"channels", "repo", "dev", repo},
		} {
			if code, _, errOut := run(t, args...); code == ExitOK || !strings.Contains(errOut, want) {
				t.Errorf("hub %s: %d %s", strings.Join(args, " "), code, errOut)
			}
		}
		if code, _, errOut := runAtTerminal(t, "yes\n", "agent", "profile", "set", "--repo", repo); code == ExitOK || !strings.Contains(errOut, want) {
			t.Errorf("hub agent profile set --repo %s: %d %s", repo, code, errOut)
		}
	}
	// Clearing needs no repo; so does a channel that has none.
	if code, out, errOut := run(t, "channels", "repo", "dev", "--clear"); code != ExitOK || !strings.Contains(out, "Updated #dev") {
		t.Fatalf("channels repo --clear: %d %s %s", code, out, errOut)
	}
	if code, out, errOut := runAtTerminal(t, "yes\n", "agent", "profile", "set", "--repo", ""); code != ExitOK || strings.Contains(out, "prefers:") {
		t.Fatalf("profile set --repo \"\": %d %s %s", code, out, errOut)
	}
}

func TestHubMeSetAndAgentNameThroughTheCLI(t *testing.T) {
	t.Parallel()
	setenv(t, "HUB_CONFIG_DIR", t.TempDir())
	setenv(t, "HUB_SERVER", startHub(t))
	setenv(t, "HUB_TOKEN", "")
	setenv(t, "HUB_TOKEN_FILE", "")
	if code, _, errOut := run(t, "login", "--email", "anna@acme.test", "--name", "Anna"); code != ExitOK {
		t.Fatalf("login: %s", errOut)
	}
	agentToken := mintAgentToken(t)
	if code, _, errOut := run(t, "me", "set", "--name", "Anna de Vries"); code != ExitForbidden || !strings.Contains(errOut, "owner-only") {
		t.Fatalf("me set without a terminal: %d %s", code, errOut)
	}
	if code, _, _ := runAtTerminal(t, "yes\n", "me", "set"); code != ExitUsage {
		t.Fatalf("me set with nothing to change: %d", code)
	}
	if code, out, errOut := runAtTerminal(t, "yes\n", "me", "set", "--name", "Anna de Vries"); code != ExitOK ||
		!strings.Contains(out, "Anna de Vries (@anna)") || !strings.Contains(out, "Anna de Vries' agent (@anna/agent)") {
		t.Fatalf("hub me set: %d %s %s", code, out, errOut)
	}
	if code, out, errOut := runAtTerminal(t, "yes\n", "agent", "profile", "set", "--name", "Ziggy"); code != ExitOK || !strings.Contains(out, "Ziggy (@anna/agent)") || !strings.Contains(out, "on behalf of Anna de Vries (@anna)") {
		t.Fatalf("hub agent profile set --name: %d %s %s", code, out, errOut)
	}
	if code, out, _ := run(t, "whoami"); code != ExitOK || !strings.Contains(out, "your agent Ziggy (@anna/agent), on behalf of Anna de Vries") ||
		!strings.Contains(out, "also mentioned as @ziggy") {
		t.Fatalf("whoami as the person: %d %s", code, out)
	}
	if code, out, _ := run(t, "agent", "profile"); code != ExitOK || !strings.Contains(out, "mention:    @ziggy (also @anna/agent)") {
		t.Fatalf("agent profile: %d %s", code, out)
	}
	// Mentioning the agent by its name works like its handle: the message names @anna/agent (#610).
	run(t, "channels", "create", "dev")
	if code, out, errOut := run(t, "--json", "post", "dev", "@ZIGGY ping"); code != ExitOK || !strings.Contains(out, `"handle":"anna/agent"`) {
		t.Fatalf("post mentioning the agent by its name: %d %s %s", code, out, errOut)
	}
	setenv(t, "HUB_TOKEN", agentToken)
	if code, out, _ := run(t, "whoami"); code != ExitOK || !strings.Contains(out, "acting as Ziggy (@anna/agent), on behalf of Anna de Vries") ||
		!strings.Contains(out, "also mentioned as @ziggy") {
		t.Fatalf("whoami as the agent: %d %s", code, out)
	}
	if code, _, errOut := runAtTerminal(t, "yes\n", "me", "set", "--name", "Boss"); code != ExitForbidden || !strings.Contains(errOut, "person_only") {
		t.Fatalf("an agent renames its owner: %d %s", code, errOut)
	}
	setenv(t, "HUB_TOKEN", "")
	if code, _, errOut := runAtTerminal(t, "yes\n", "agent", "profile", "set", "--name", "Anna de Vries"); code == ExitOK || !strings.Contains(errOut, "name_taken") {
		t.Fatalf("a name equal to the person's: %d %s", code, errOut)
	}
}
