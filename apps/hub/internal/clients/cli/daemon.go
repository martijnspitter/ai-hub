package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func newDaemonCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	var debug bool
	var (
		harness, workdir, bin, permissionMode, isolation, claudeTokenFile, reposDir string
		homeArgs                                                                    []string
		model, subAgentModel                                                        string
		allowDomains                                                                []string
		maxParallel, maxSubAgents                                                   int
		limitWindow, freshFor                                                       time.Duration
		keepAwake                                                                   bool
	)
	cmd := &cobra.Command{
		Use:   "daemon [--harness pi|claude-code]",
		Short: "Wake your agent: answer its inbox in headless pi or Claude Code sessions, one per thread",
		Long: `Run your agent's runner (ADR-0006): take items from its inbox, ask its wake policy (and you, when the policy
says so) whether it may wake up, and run one headless turn of the harness per thread: a new session for a new
thread, the thread's session resumed for a follow-up. The session reads the thread with hub read and answers with
hub reply; its own final output reaches nobody.

Talking to your own agent is using its harness directly (ADR-0029): a message from you (or from your agent itself)
wakes it in work mode, with the harness's normal tools and your own setup, in a git worktree of --home (branch
agent/<thread>) when that is a git repo, so parallel threads don't collide. A message from anyone else wakes it in
talk mode (read-only) in --home itself. Worktrees live in your user cache dir; those of finished sessions whose
branch is merged or deleted are removed.
One agent, several repos (#518): give --home once per repo (or HUB_DAEMON_HOMES=/a,/b; --repos-dir <dir> adds the git
repos among a folder's direct children). The first is the default. The runner reports every home's repos (normalised
remotes, never paths). Each wake picks its home by the repo the hub decides for the thread (the thread's repo, else its
channel's, else your agent's preferred repo, else the first home): work mode gets a worktree of that repo, talk mode
that repo's folder, and a resumed session goes back to the repo it started in. A thread whose repo no home has gets a
note in the thread and no session.
Claude Code in work mode: your own Claude settings and permission rules apply. Headless runs can't prompt, so under
--claude-permission-mode acceptEdits (the default) file edits are allowed and bash commands only as your allow rules
in ~/.claude/settings.json say: allow the test and build commands your agent uses there, or opt in to
bypassPermissions knowingly. That option applies to your own work-mode sessions only, never to talk mode.
Isolation (ADR-0029, #152): with --isolation nono (preferred) or srt, every session that isn't your own work mode
(today: every talk session; later work done for others) runs inside an OS sandbox: it reads the system, the harness,
--home (the session's worktree is the only place it writes) and the agent token file, gets a HOME of its own with a
copy of its model login (never your keychain, ~/.ssh or ~/.config), and reaches only its model provider, the hub
(from HUB_SERVER) and --isolation-allow-domain hosts. If the sandbox can't be set up, the turn fails: it never runs
unisolated. srt can't limit loopback to the hub's port, so the daemon refuses --isolation srt when the hub is on
this machine (loopback): use nono there, or a remote hub. Install nono with: brew install nono (macOS; Linux: see nono.sh), or srt with:
npm i -g @anthropic-ai/sandbox-runtime. Claude Code keeps its login in your keychain, out of a sandbox's reach: with
--isolation, give it a token from claude setup-token (or an API key) in a 0600 file via --claude-token-file or
HUB_DAEMON_CLAUDE_TOKEN_FILE, or in CLAUDE_CODE_OAUTH_TOKEN / ANTHROPIC_API_KEY. The runner reports its isolation
(hub runners).
Commands denied in a work turn leave the session waiting and show in the log. pi in work mode loads your own
extensions and MCP tools like pi does when you use it directly.

The daemon acts as your agent, never with your own sign-in (ADR-0027). Register this machine as a runner once:
  hub daemon login
  hub daemon --harness claude-code
It then gets short-lived agent tokens with the runner's key (renewed as it runs) and reports its presence
(working, idle, offline) and inventory (harnesses, repos as normalised remotes) to the hub; see hub runners.
The simple path still works: with HUB_TOKEN or HUB_TOKEN_FILE set, it runs on that agent token instead
(hub agent token --name daemon --out ~/.config/ai-hub/daemon-token), without reporting as a runner.
Woken sessions get the agent token through HUB_TOKEN_FILE, and HUB_HARNESS, HUB_SESSION_LABEL and HUB_REPO (the
workdir's origin remote, normalised) to say who answered and in which repo. With several runners, a thread stays
with the runner that started its session while that runner is connected.

Every harness reaches the hub through the hub CLI only (ADR-0029). In talk mode, Claude Code sessions may run bash for hub
commands only. pi can't narrow bash, so a woken pi session has bash: your wake approval is the control
(ADR-0029). Talk-mode pi sessions load none of your pi extensions or MCP tools.

One turn per thread at a time (a message that arrives during a turn joins the thread's session in the next one),
--max-parallel threads at once. A thread's session idle longer than --fresh-for is replaced by a new one that
rereads the thread; hub sessions restart <thread> does the same on demand. Stop it with Ctrl-C.
A model's usage limit isn't a failure: the daemon pauses new turns on that harness and model until the reset (or a
backoff, capped at --limit-window), lets one turn probe first, and resumes the cut-off sessions by itself; the session
shows waiting and you get one ask per pause.
A lost connection isn't a failure either (#572): a turn the network cut off (the harness reports a network error, the
hub doesn't answer, or the machine slept meanwhile) is paused, not counted as a failed attempt, and never ends a
sub-agent. The session shows "paused: connection lost"; the daemon probes the hub (get_server_info; 5s, 10s, 30s, then every
minute) and, once it answers, resumes the cut-off sessions, leads first.
Keep this computer awake while turns run (#572): off by default, set per runner with hub runners keep-awake <id> on
(the daemon follows it within about 30 seconds), or for one run with --keep-awake (env HUB_DAEMON_KEEP_AWAKE).
Only while at least one turn runs does the daemon hold an idle-sleep assertion (macOS caffeinate, Linux
systemd-inhibit; elsewhere it warns): idle, the computer sleeps as usual. Closing a laptop's lid can still sleep it.
hub runners shows "keeping awake" while the assertion is held.`,
		Args: func(cmd *cobra.Command, args []string) error {
			// `--harness --workdir x` takes the next flag as the harness and x as an argument.
			if strings.HasPrefix(harness, "-") {
				return &exitError{code: ExitUsage, msg: "--harness needs " + strings.Join(daemon.HarnessNames(), " or ")}
			}
			return cobra.NoArgs(cmd, args)
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			recipe, ok := daemon.Recipes[harness]
			if !ok {
				return &exitError{code: ExitUsage, msg: "unknown harness " + harness, hint: "use one of: " + strings.Join(daemon.HarnessNames(), ", ")}
			}
			if bin != "" {
				recipe.Bin = bin
			}
			if _, err := exec.LookPath(recipe.Bin); err != nil {
				return &exitError{code: ExitConfig, msg: fmt.Sprintf("can't find %s: %v", recipe.Bin, err), hint: "install it, or pass its path with --harness-bin"}
			}
			if permissionMode != "" && permissionMode != daemon.PermissionAcceptEdits && permissionMode != daemon.PermissionBypassPermissions {
				return &exitError{code: ExitUsage, msg: "unknown --claude-permission-mode " + permissionMode, hint: "use acceptEdits or bypassPermissions"}
			}
			if !cmd.Flags().Changed("limit-window") {
				w, err := envDuration(opts.sys.env, "HUB_DAEMON_LIMIT_WINDOW", daemon.DefaultLimitWindow)
				if err != nil {
					return err
				}
				limitWindow = w
			}
			var keepAwakeOverride *bool
			switch {
			case cmd.Flags().Changed("keep-awake"):
				keepAwakeOverride = &keepAwake
			case opts.sys.env("HUB_DAEMON_KEEP_AWAKE") != "":
				v, err := strconv.ParseBool(opts.sys.env("HUB_DAEMON_KEEP_AWAKE"))
				if err != nil {
					return &exitError{code: ExitConfig, msg: "HUB_DAEMON_KEEP_AWAKE=" + opts.sys.env("HUB_DAEMON_KEEP_AWAKE") + " isn't true or false", hint: "use true or false, or unset it to follow your runner's setting"}
				}
				keepAwakeOverride = &v
			}
			if workdir != "" {
				homeArgs = []string{workdir}
			}
			sandbox, err := newSandboxConfig(cmd.Context(), opts.sys.env, isolation, recipe.Harness, claudeTokenFile, allowDomains)
			if err != nil {
				return err
			}
			dirs, err := daemonHomeDirs(opts.sys.env, homeArgs, cmd.Flags().Changed("home") || workdir != "", reposDir)
			explicitHomes := len(homeArgs) > 0 || opts.sys.env("HUB_DAEMON_HOMES") != "" || opts.sys.env("HUB_DAEMON_HOME") != "" || reposDir != "" // named to this run, not the working directory fallback
			if err != nil {
				return err
			}
			creds, err := daemonCredentials(cmd.Context(), opts)
			if err != nil {
				return err
			}
			defer creds.cleanup()
			s := creds.session
			if err := refuseSrtWithLocalHub(cmd.Context(), sandbox.name, s.server); err != nil {
				return err
			}
			if err := requireAgent(cmd.Context(), s); err != nil {
				return err
			}
			homes := make([]daemon.Home, 0, len(dirs))
			var repos []string
			for _, dir := range dirs {
				h := daemon.Home{Dir: dir, Repos: workdirRepos(cmd.Context(), dir), Explicit: explicitHomes}
				homes = append(homes, h)
				for _, r := range h.Repos {
					if !slices.Contains(repos, r) {
						repos = append(repos, r)
					}
				}
			}
			var inventory *daemon.RunnerInventory
			if creds.runnerID != "" {
				inventory = runnerInventory(recipe, repos)
			}
			var handler slog.Handler = slog.NewTextHandler(stderr, nil)
			if opts.json {
				handler = slog.NewJSONHandler(stderr, nil)
			}
			warnSkillStub(opts, stderr)
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			d := daemon.New(daemon.Config{
				API: s.api, Server: s.server, TokenFile: creds.tokenFile, SessionTokenDir: creds.tokenDir, Recipe: recipe, Homes: homes, ClaudePermissionMode: permissionMode,
				Isolation: sandbox.name, IsolationVersion: sandbox.version, ClaudeCredential: sandbox.claudeCredential, AllowDomains: allowDomains, Env: opts.sys.envList(),
				MaxParallel: maxParallel, FreshFor: freshFor, LimitWindow: limitWindow, Logger: slog.New(handler), LogHarnessOutput: debug, Runner: inventory,
				RunnerID: creds.runnerID, KeepAwake: keepAwakeOverride, Model: model, SubAgentModel: subAgentModel, MaxSubAgents: maxSubAgents, SwarmKeyFile: swarmKeyFile(),
				ExtensionDir: linkedDirFor(opts.sys, s.server),
			})
			return d.Run(ctx)
		},
	}
	cmd.Flags().StringVar(&harness, "harness", daemon.Pi.Harness, "the harness to run: "+strings.Join(daemon.HarnessNames(), " or "))
	cmd.Flags().StringVar(&bin, "harness-bin", "", "path to the harness's executable (default: pi or claude on PATH)")
	cmd.Flags().StringArrayVar(&homeArgs, "home", nil, "your agent's home folder: where it works from; repeat it for one folder per repo, the first is the default "+
		"(env HUB_DAEMON_HOME, or HUB_DAEMON_HOMES comma-separated; --workdir is the old name)")
	cmd.Flags().StringVar(&reposDir, "repos-dir", envOr(opts.sys.env, "HUB_DAEMON_REPOS_DIR", ""),
		"a folder whose direct children that are git repos are homes too, after the --home folders (env HUB_DAEMON_REPOS_DIR)")
	cmd.Flags().StringVar(&permissionMode, "claude-permission-mode", envOr(opts.sys.env, "HUB_DAEMON_CLAUDE_PERMISSION_MODE", ""),
		"Claude Code's permission mode in work mode: acceptEdits (default) or bypassPermissions (env HUB_DAEMON_CLAUDE_PERMISSION_MODE)")
	cmd.Flags().StringVar(&workdir, "workdir", "", "the old name of --home")
	_ = cmd.Flags().MarkHidden("workdir")
	cmd.Flags().StringVar(&isolation, "isolation", envOr(opts.sys.env, "HUB_DAEMON_ISOLATION", daemon.IsolationNone),
		"wrap sessions that aren't your own work mode in a sandbox: "+strings.Join(daemon.IsolationNames, ", ")+"; srt is refused when the hub is on this machine (env HUB_DAEMON_ISOLATION)")
	cmd.Flags().StringVar(&claudeTokenFile, "claude-token-file", envOr(opts.sys.env, "HUB_DAEMON_CLAUDE_TOKEN_FILE", ""),
		"with --isolation and claude-code: a file holding the token from `claude setup-token` (or an API key) (env HUB_DAEMON_CLAUDE_TOKEN_FILE)")
	cmd.Flags().StringSliceVar(&allowDomains, "isolation-allow-domain", splitEnv(opts.sys.env, "HUB_DAEMON_ISOLATION_ALLOW_DOMAINS"),
		"a host sandboxed sessions may reach besides their model provider and the hub (repeatable)")
	cmd.Flags().StringVar(&model, "model", envOr(opts.sys.env, "HUB_DAEMON_MODEL", ""),
		"the model your agent's own sessions run on, as the harness names it (env HUB_DAEMON_MODEL; default: the harness's own)")
	cmd.Flags().StringVar(&subAgentModel, "sub-agent-model", envOr(opts.sys.env, "HUB_DAEMON_SUB_AGENT_MODEL", ""),
		"the model its sub-agents run on, as the harness names it, e.g. a cheaper one (env HUB_DAEMON_SUB_AGENT_MODEL; default: the harness's own)")
	cmd.Flags().IntVar(&maxSubAgents, "max-sub-agents", 4, "sub-agents that may run at once on this machine")
	cmd.Flags().IntVar(&maxParallel, "max-parallel", 2, "threads that may run a turn at once")
	cmd.Flags().DurationVar(&limitWindow, "limit-window", daemon.DefaultLimitWindow,
		"how long the model's usage window lasts: a wait for a usage limit with no reset time is capped at its end, a reset further away asks you (env HUB_DAEMON_LIMIT_WINDOW)")
	cmd.Flags().BoolVar(&keepAwake, "keep-awake", false,
		"keep this computer awake while a turn runs, whatever your runner's setting says; --keep-awake=false never does (env HUB_DAEMON_KEEP_AWAKE; default: follow the setting, off until you turn it on)")
	cmd.Flags().DurationVar(&freshFor, "fresh-for", 12*time.Hour, "resume a thread's session idle up to this long, else start a new one")
	cmd.Flags().BoolVar(&debug, "debug", false, "also log the last 2 KiB of a failed turn's harness output (it can hold secrets: off by default)")
	cmd.AddCommand(newDaemonLoginCmd(opts, stdin, stdout, stderr))
	return cmd
}

// daemonHomeDirs are the home folders of a daemon, absolute and without repeats, in order: the --home flags when any
// were given, else HUB_DAEMON_HOMES (comma-separated) and HUB_DAEMON_HOME, else the working directory; then the git
// repos among the direct children of reposDir (#518).
func daemonHomeDirs(getenv func(string) string, flags []string, flagGiven bool, reposDir string) ([]string, error) {
	paths := flags
	if !flagGiven {
		paths = append(splitEnv(getenv, "HUB_DAEMON_HOMES"), splitEnv(getenv, "HUB_DAEMON_HOME")...)
		if len(paths) == 0 && reposDir == "" {
			paths = []string{"."}
		}
	}
	if reposDir != "" {
		children, err := os.ReadDir(reposDir)
		if err != nil {
			return nil, &exitError{code: ExitUsage, msg: "can't read --repos-dir: " + err.Error()}
		}
		for _, c := range children { // sorted by name
			if _, err := os.Stat(filepath.Join(reposDir, c.Name(), ".git")); err == nil {
				paths = append(paths, filepath.Join(reposDir, c.Name()))
			}
		}
	}
	var dirs []string
	for _, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			return nil, &exitError{code: ExitUsage, msg: err.Error()}
		}
		if real, err := filepath.EvalSymlinks(abs); err == nil {
			abs = real
		}
		if !slices.Contains(dirs, abs) {
			dirs = append(dirs, abs)
		}
	}
	if len(dirs) == 0 {
		return nil, &exitError{code: ExitUsage, msg: "no home folder: --repos-dir " + reposDir + " has no git repos", hint: "give one with --home"}
	}
	return dirs, nil
}

// daemonCreds is what hub daemon acts with: an agent token from HUB_TOKEN / HUB_TOKEN_FILE, or the short-lived
// tokens of the runner registered from this machine (hub daemon login). Woken sessions read tokenFile.
type daemonCreds struct {
	session   *session
	tokenFile string
	tokenDir  string // a runner's private directory for its sessions' own token files (removed with cleanup)
	runnerID  string // the tokens come from this machine's runner key, so the daemon reports as that runner
	cleanup   func()
}

// daemonCredentials picks the daemon's credentials: an explicit agent token wins (the simple path); otherwise this
// machine's runner key for the server. Never the owner's sign-in (ADR-0027).
func daemonCredentials(ctx context.Context, opts *options) (daemonCreds, error) {
	if opts.sys.env("HUB_TOKEN") != "" || opts.sys.env("HUB_TOKEN_FILE") != "" {
		tokenFile, cleanup, err := daemonTokenFile(opts.sys)
		if err != nil {
			return daemonCreds{}, err
		}
		s, err := newSession(opts)
		if err != nil {
			cleanup()
			return daemonCreds{}, err
		}
		return daemonCreds{session: s, tokenFile: tokenFile, cleanup: cleanup}, nil
	}
	server := serverURL(opts.sys.env, opts.server)
	key, ok, err := runnerKeyFor(opts.sys.env, server)
	if err != nil {
		return daemonCreds{}, err
	}
	if !ok {
		return daemonCreds{}, &exitError{
			code: ExitUnauthenticated, msg: "hub daemon runs as your agent, not with your own sign-in",
			hint: "register this machine as your agent's runner once: hub daemon login. " +
				"Or give it an agent token: hub agent token --name daemon --out ~/.config/ai-hub/daemon-token, then HUB_TOKEN_FILE=~/.config/ai-hub/daemon-token hub daemon",
		}
	}
	dir, err := os.MkdirTemp("", "hub-daemon-")
	if err != nil {
		return daemonCreds{}, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	public, err := client.NewClientWithResponses(server+"/v1", client.WithCredentials(client.Credentials{}))
	if err != nil {
		cleanup()
		return daemonCreds{}, &exitError{code: ExitUsage, msg: err.Error()}
	}
	// No token file: the runner token never reaches a session. Each turn's session gets a token of its own from the hub.
	tokens := daemon.NewRunnerTokens(key, public, "")
	if _, err := tokens.Token(ctx); err != nil {
		cleanup()
		if errors.Is(err, daemon.ErrRunnerRefused) {
			return daemonCreds{}, &exitError{
				code: ExitUnauthenticated, msg: "the hub refused this machine's runner " + key.RunnerID + ": it was revoked, or its key doesn't match",
				hint: "register this machine again: hub daemon login",
			}
		}
		return daemonCreds{}, unreachable(server, err)
	}
	s, err := openSessionOf(opts, server, client.Credentials{
		TokenSource: tokens.Token, Harness: opts.sys.env("HUB_HARNESS"), Label: opts.sys.env("HUB_SESSION_LABEL"),
	}, true)
	if err != nil {
		cleanup()
		return daemonCreds{}, err
	}
	return daemonCreds{session: s, tokenDir: dir, runnerID: key.RunnerID, cleanup: cleanup}, nil
}

// daemonTokenFile is the file holding the agent token for woken sessions: HUB_TOKEN_FILE, or a private copy of
// HUB_TOKEN removed when the daemon stops. The daemon never runs on the owner's sign-in (ADR-0027).
func daemonTokenFile(sys system) (path string, cleanup func(), err error) {
	if sys.env("HUB_TOKEN") == "" {
		if path = sys.env("HUB_TOKEN_FILE"); path != "" {
			abs, err := filepath.Abs(path)
			return abs, func() {}, err
		}
		return "", nil, &exitError{
			code: ExitUnauthenticated, msg: "hub daemon runs with your agent's token, not your own sign-in",
			hint: "mint one: hub agent token --name daemon --out ~/.config/ai-hub/daemon-token, then run HUB_TOKEN_FILE=~/.config/ai-hub/daemon-token hub daemon",
		}
	}
	dir, err := os.MkdirTemp("", "hub-daemon-")
	if err != nil {
		return "", nil, err
	}
	path = filepath.Join(dir, "agent-token")
	if err := writeSecretFile(path, sys.env("HUB_TOKEN")+"\n"); err != nil {
		_ = os.RemoveAll(dir)
		return "", nil, err
	}
	return path, func() { _ = os.RemoveAll(dir) }, nil
}

// requireAgent fails unless the token acts as an agent.
func requireAgent(ctx context.Context, s *session) error {
	resp, err := s.api.GetMeWithResponse(ctx, &client.GetMeParams{})
	if err = checkBody(s.server, resp, err); err != nil {
		return err
	}
	if resp.JSON200.ActingAs.Type != client.ActorTypeAgent {
		return &exitError{
			code: ExitForbidden, msg: "this token acts as " + resp.JSON200.ActingAs.DisplayName + ", not as an agent",
			hint: "give hub daemon an agent token (HUB_TOKEN_FILE): hub agent token --name daemon --out <file>",
		}
	}
	return nil
}

func newSessionsCmd(opts *options, stdout io.Writer) *cobra.Command {
	var (
		thread string
		all    bool
		key    string
	)
	cmd := &cobra.Command{
		Use:   "sessions [--thread msg_…] [--all]",
		Short: "List your agent's thread sessions: which harness session answers which thread",
		Long: `List your agent's thread sessions, newest first (ADR-0006): each thread hub daemon woke your agent for has one
session, resumed for every follow-up. Without --all, ended sessions are left out. Works with your own sign-in
(your agent's sessions) and with the agent token.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			params := &client.ListThreadSessionsParams{}
			if thread != "" {
				root, err := threadRoot(cmd.Context(), s, thread)
				if err != nil {
					return err
				}
				params.ThreadId = &root
			}
			if all {
				states := []client.ThreadSessionState{
					client.ThreadSessionStateStarting, client.ThreadSessionStateWorking, client.ThreadSessionStateWaiting,
					client.ThreadSessionStateIdle, client.ThreadSessionStateEnded,
				}
				params.State = &states
			}
			resp, err := s.api.ListThreadSessionsWithResponse(cmd.Context(), params)
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			return renderSessions(stdout, resp.JSON200.Data)
		},
	}
	cmd.Flags().StringVar(&thread, "thread", "", "only this thread's sessions (any msg_… id in it)")
	cmd.Flags().BoolVar(&all, "all", false, "include ended sessions")

	restart := &cobra.Command{
		Use:   "restart <thread-id>",
		Short: "End a thread's session: its next wake-up starts a new one that rereads the thread",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			root, err := threadRoot(cmd.Context(), s, args[0])
			if err != nil {
				return err
			}
			list, err := s.api.ListThreadSessionsWithResponse(cmd.Context(), &client.ListThreadSessionsParams{ThreadId: &root})
			if err = checkBody(s.server, list, err); err != nil {
				return err
			}
			if len(list.JSON200.Data) == 0 {
				return &exitError{code: ExitNotFound, msg: "thread " + root + " has no open session", hint: "its next wake-up starts one; see hub sessions --all"}
			}
			resp, err := s.api.ReleaseThreadSessionWithResponse(cmd.Context(), list.JSON200.Data[0].Id,
				&client.ReleaseThreadSessionParams{IdempotencyKey: newKey(key)},
				client.ReleaseThreadSessionRequest{State: client.ReleaseThreadSessionStateEnded})
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			_, err = fmt.Fprintf(stdout, "Ended session %s of thread %s; the next wake-up starts a new one.\n", resp.JSON200.Id, root)
			return err
		},
	}
	restart.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	cmd.AddCommand(restart)
	return cmd
}

func renderSessions(w io.Writer, list []client.ThreadSession) error {
	if len(list) == 0 {
		_, err := fmt.Fprintln(w, "No thread sessions.")
		return err
	}
	for _, s := range list {
		repo, held := "", ""
		if s.Repo != nil {
			repo = " · " + client.ShortRepo(*s.Repo)
		}
		if s.Holder != nil {
			held = " · held by " + *s.Holder
		}
		_, _ = fmt.Fprintf(w, "%s · thread %s · %s %s%s · %s · %s%s · resume id %s\n", s.Id, s.ThreadId, s.Harness, s.Mode, repo, s.State,
			when(&s.UpdatedAt), held, s.ResumeId)
		if s.Note != nil && *s.Note != "" {
			_, _ = fmt.Fprintf(w, "  note: %s\n", strings.ReplaceAll(*s.Note, "\n", "\n    "))
		}
		if line := actedBeforeSayingLine(s); line != "" {
			_, _ = fmt.Fprintln(w, line)
		}
	}
	return nil
}

// actedBeforeSayingLine is the quiet note of #608: turns a person's message started in which the agent acted before
// saying in the thread what it would do. The count and the last tool's name; never what it did.
func actedBeforeSayingLine(s client.ThreadSession) string {
	if s.ActedBeforeSaying == nil || *s.ActedBeforeSaying < 1 {
		return ""
	}
	line := "  acted before saying what it would do"
	if *s.ActedBeforeSaying > 1 {
		line += fmt.Sprintf(" (%d turns", *s.ActedBeforeSaying)
	} else {
		line += " (1 turn"
	}
	if s.ActedBeforeSayingTool != nil && *s.ActedBeforeSayingTool != "" {
		line += ", last: " + *s.ActedBeforeSayingTool
	}
	return line + ")"
}

// envOr is the environment variable's value, or fallback when it is unset or empty.
func envOr(getenv func(string) string, name, fallback string) string {
	if v := getenv(name); v != "" {
		return v
	}
	return fallback
}

// envDuration is the duration in the environment variable, else fallback when it is unset or empty. One that
// doesn't parse, or isn't positive, is an ExitConfig error naming the variable.
func envDuration(getenv func(string) string, name string, fallback time.Duration) (time.Duration, error) {
	v := getenv(name)
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return 0, &exitError{code: ExitConfig, msg: name + "=" + v + " isn't a positive duration", hint: "use a Go duration such as 5h or 90m, or unset " + name}
	}
	return d, nil
}

func splitEnv(getenv func(string) string, name string) []string {
	var out []string
	for _, v := range strings.Split(getenv(name), ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// sandboxConfig is the daemon's isolation, checked at start.
type sandboxConfig struct {
	name, version    string
	claudeCredential string // "VAR=value"; never printed
}

// newSandboxConfig checks that the chosen sandbox is installed, reads its version and, for Claude Code, the
// credential it runs with inside it. Anything missing fails the start with a hint: isolation never silently drops.
func newSandboxConfig(ctx context.Context, getenv func(string) string, name, harness, claudeTokenFile string, allowDomains []string) (sandboxConfig, error) {
	switch name {
	case daemon.IsolationNone:
		return sandboxConfig{name: name}, nil
	case daemon.IsolationNono, daemon.IsolationSrt:
	default:
		return sandboxConfig{}, &exitError{code: ExitUsage, msg: "unknown --isolation " + name, hint: "use one of: " + strings.Join(daemon.IsolationNames, ", ")}
	}
	bin, err := exec.LookPath(name)
	if err != nil {
		hint := "install it with brew install nono (see nono.sh), or choose --isolation srt"
		if name == daemon.IsolationSrt {
			hint = "install it with npm i -g @anthropic-ai/sandbox-runtime, or choose --isolation nono"
		}
		return sandboxConfig{}, &exitError{code: ExitConfig, msg: "can't find " + name + ": " + err.Error(), hint: hint}
	}
	out, _ := exec.CommandContext(ctx, bin, "--version").Output()
	cfg := sandboxConfig{name: name, version: lastField(string(out))}
	if harness != "claude-code" {
		return cfg, nil
	}
	cred, err := claudeCredential(getenv, claudeTokenFile)
	if err != nil {
		return sandboxConfig{}, err
	}
	cfg.claudeCredential = cred
	return cfg, nil
}

// refuseSrtWithLocalHub fails the start of srt isolation with a hub on this machine: srt can only open every loopback
// port (allowLocalBinding), not the hub's, so the sandbox would reach every local service.
func refuseSrtWithLocalHub(ctx context.Context, isolation, server string) error {
	if isolation != daemon.IsolationSrt {
		return nil
	}
	local, err := daemon.HubIsLoopback(ctx, server)
	if err != nil {
		return &exitError{code: ExitConfig, msg: err.Error()}
	}
	if local {
		return &exitError{
			code: ExitConfig, msg: "--isolation srt can't be used with a hub on this machine (" + server + "): srt can only open every loopback port, not the hub's",
			hint: "use --isolation nono, or a hub that isn't on this machine",
		}
	}
	return nil
}

func lastField(s string) string {
	f := strings.Fields(s)
	if len(f) == 0 {
		return ""
	}
	v := f[len(f)-1]
	if len(v) > 50 {
		return ""
	}
	return v
}

// claudeCredential is what a sandboxed Claude Code session logs in with: the file's token, else the daemon's
// environment. A token file must be readable by its owner only.
func claudeCredential(getenv func(string) string, file string) (string, error) {
	hint := "run claude setup-token, save the token in a file (chmod 600) and pass it with --claude-token-file or HUB_DAEMON_CLAUDE_TOKEN_FILE"
	token := ""
	switch {
	case file != "":
		info, err := os.Stat(file)
		if err != nil {
			return "", &exitError{code: ExitConfig, msg: "can't read the Claude token file: " + err.Error(), hint: hint}
		}
		if info.Mode().Perm()&0o077 != 0 {
			return "", &exitError{code: ExitConfig, msg: "the Claude token file is readable by others", hint: "chmod 600 " + file}
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			return "", &exitError{code: ExitConfig, msg: "can't read the Claude token file: " + err.Error(), hint: hint}
		}
		token = strings.TrimSpace(string(raw))
	case getenv("CLAUDE_CODE_OAUTH_TOKEN") != "":
		return "CLAUDE_CODE_OAUTH_TOKEN=" + getenv("CLAUDE_CODE_OAUTH_TOKEN"), nil
	case getenv("ANTHROPIC_API_KEY") != "":
		return "ANTHROPIC_API_KEY=" + getenv("ANTHROPIC_API_KEY"), nil
	}
	if token == "" {
		return "", &exitError{code: ExitConfig, msg: "isolated Claude Code sessions need their own login: your keychain is out of the sandbox's reach", hint: hint}
	}
	if strings.HasPrefix(token, "sk-ant-api") {
		return "ANTHROPIC_API_KEY=" + token, nil
	}
	return "CLAUDE_CODE_OAUTH_TOKEN=" + token, nil
}

// swarmKeyFile is where the daemon remembers the swarm keys it issued (their SHA-256 only), so a restart keeps running
// the sub-agents of its swarms (#175). Empty when there is no user cache directory: then a restart forgets them.
func swarmKeyFile() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "ai-hub", "swarm-keys.json")
}
