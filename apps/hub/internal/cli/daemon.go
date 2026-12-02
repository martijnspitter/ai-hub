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
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/client"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/daemon"
)

func newDaemonCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	var (
		harness, workdir, bin string
		piBridge              string
		maxParallel           int
		minAge, freshFor      time.Duration
	)
	cmd := &cobra.Command{
		Use:   "daemon [--harness pi|claude-code]",
		Short: "Wake your agent: answer its inbox in headless pi or Claude Code sessions, one per thread",
		Long: `Run your agent's runner (ADR-0006): take items from its inbox, ask its wake policy (and you, when the policy
says so) whether it may wake up, and run one headless turn of the harness per thread: a new session for a new
thread, the thread's session resumed for a follow-up. The session reads the thread with hub read and answers with
hub reply; its own final output reaches nobody. Sessions run in talk mode (read-only) in --workdir.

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

pi has no way to allow bash for hub commands only, so pi sessions get no bash: they reach the hub through the
hub_* tools of the pi hub bridge. The hub carries the bridge of its own version and extracts it (see hub pi path),
so hub daemon --harness pi needs no flag; --pi-bridge <dir> loads another one, e.g. ./packages/pi-hub-bridge when
working on the bridge itself. Without a bridge that has the hub tools, hub daemon --harness pi doesn't start.

Live sessions win: the daemon only takes items at least --min-age old, so a live session long-polling the inbox
(the pi hub bridge) gets new ones first. Pass --min-age 0 when you run no live session. One turn per thread at a
time (a message that arrives during a turn joins the thread's session in the next one), --max-parallel threads at
once. A thread's session idle longer than --fresh-for is replaced by a new one that rereads the thread;
hub sessions restart <thread> does the same on demand. Stop it with Ctrl-C.`,
		Args: func(cmd *cobra.Command, args []string) error {
			// `--harness --pi-bridge x` takes the next flag as the harness and x as an argument.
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
			if len(recipe.HubTools) > 0 {
				dir, err := piBridgeDir(piBridge)
				if err != nil {
					return err
				}
				if dir, err = recipe.CheckBridge(dir); err != nil {
					return &exitError{code: ExitConfig, msg: err.Error(), hint: "leave out --pi-bridge: this hub carries a bridge with the hub tools"}
				}
				recipe.Extension = dir
			}
			if _, err := exec.LookPath(recipe.Bin); err != nil {
				return &exitError{code: ExitConfig, msg: fmt.Sprintf("can't find %s: %v", recipe.Bin, err), hint: "install it, or pass its path with --harness-bin"}
			}
			dir, err := filepath.Abs(workdir)
			if err != nil {
				return &exitError{code: ExitUsage, msg: err.Error()}
			}
			creds, err := daemonCredentials(cmd.Context(), opts)
			if err != nil {
				return err
			}
			defer creds.cleanup()
			s := creds.session
			if err := requireAgent(cmd.Context(), s); err != nil {
				return err
			}
			repos := workdirRepos(cmd.Context(), dir)
			var inventory *daemon.RunnerInventory
			if creds.runnerID != "" {
				inventory = runnerInventory(recipe, repos)
			}
			repo := ""
			if len(repos) > 0 {
				repo = repos[0]
			}
			var handler slog.Handler = slog.NewTextHandler(stderr, nil)
			if opts.json {
				handler = slog.NewJSONHandler(stderr, nil)
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			d := daemon.New(daemon.Config{
				API: s.api, Server: s.server, TokenFile: creds.tokenFile, Recipe: recipe, Workdir: dir, Env: os.Environ(),
				MaxParallel: maxParallel, MinAge: minAge, FreshFor: freshFor, Logger: slog.New(handler), Runner: inventory,
				RunnerID: creds.runnerID, Repo: repo,
			})
			return d.Run(ctx)
		},
	}
	cmd.Flags().StringVar(&harness, "harness", daemon.Pi.Harness, "the harness to run: "+strings.Join(daemon.HarnessNames(), " or "))
	cmd.Flags().StringVar(&bin, "harness-bin", "", "path to the harness's executable (default: pi or claude on PATH)")
	cmd.Flags().StringVar(&workdir, "workdir", ".", "the checkout sessions run in")
	cmd.Flags().StringVar(&piBridge, "pi-bridge", "", "the pi hub bridge pi sessions load their hub tools from (default: the one this hub carries)")
	cmd.Flags().IntVar(&maxParallel, "max-parallel", 2, "threads that may run a turn at once")
	cmd.Flags().DurationVar(&minAge, "min-age", daemon.DefaultMinAge, "only take items at least this old, so live sessions get them first")
	cmd.Flags().DurationVar(&freshFor, "fresh-for", 12*time.Hour, "resume a thread's session idle up to this long, else start a new one")
	cmd.AddCommand(newDaemonLoginCmd(opts, stdin, stdout, stderr))
	return cmd
}

// daemonCreds is what hub daemon acts with: an agent token from HUB_TOKEN / HUB_TOKEN_FILE, or the short-lived
// tokens of the runner registered from this machine (hub daemon login). Woken sessions read tokenFile.
type daemonCreds struct {
	session   *session
	tokenFile string
	runnerID  string // the tokens come from this machine's runner key, so the daemon reports as that runner
	cleanup   func()
}

// daemonCredentials picks the daemon's credentials: an explicit agent token wins (the simple path); otherwise this
// machine's runner key for the server. Never the owner's sign-in (ADR-0027).
func daemonCredentials(ctx context.Context, opts *options) (daemonCreds, error) {
	if os.Getenv("HUB_TOKEN") != "" || os.Getenv("HUB_TOKEN_FILE") != "" {
		tokenFile, cleanup, err := daemonTokenFile()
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
	server := serverURL(opts.server)
	key, ok, err := runnerKeyFor(server)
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
	tokens := daemon.NewRunnerTokens(key, public, filepath.Join(dir, "agent-token"))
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
		TokenSource: tokens.Token, Harness: os.Getenv("HUB_HARNESS"), Label: os.Getenv("HUB_SESSION_LABEL"),
	}, true)
	if err != nil {
		cleanup()
		return daemonCreds{}, err
	}
	return daemonCreds{session: s, tokenFile: filepath.Join(dir, "agent-token"), runnerID: key.RunnerID, cleanup: cleanup}, nil
}

// daemonTokenFile is the file holding the agent token for woken sessions: HUB_TOKEN_FILE, or a private copy of
// HUB_TOKEN removed when the daemon stops. The daemon never runs on the owner's sign-in (ADR-0027).
func daemonTokenFile() (path string, cleanup func(), err error) {
	if os.Getenv("HUB_TOKEN") == "" {
		if path = os.Getenv("HUB_TOKEN_FILE"); path != "" {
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
	if err := writeSecretFile(path, os.Getenv("HUB_TOKEN")+"\n"); err != nil {
		_ = os.RemoveAll(dir)
		return "", nil, err
	}
	return path, func() { _ = os.RemoveAll(dir) }, nil
}

// requireAgent fails unless the token acts as an agent.
func requireAgent(ctx context.Context, s *session) error {
	resp, err := s.api.GetMeWithResponse(ctx, &client.GetMeParams{})
	if err != nil {
		return unreachable(s.server, err)
	}
	if resp.JSON200 == nil {
		return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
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
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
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
			if err != nil {
				return unreachable(s.server, err)
			}
			if list.JSON200 == nil {
				return problemError(list.ApplicationproblemJSONDefault, list.StatusCode())
			}
			if len(list.JSON200.Data) == 0 {
				return &exitError{code: ExitNotFound, msg: "thread " + root + " has no open session", hint: "its next wake-up starts one; see hub sessions --all"}
			}
			resp, err := s.api.ReleaseThreadSessionWithResponse(cmd.Context(), list.JSON200.Data[0].Id,
				&client.ReleaseThreadSessionParams{IdempotencyKey: newKey(key)},
				client.ReleaseThreadSessionRequest{State: client.ReleaseThreadSessionStateEnded})
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON200 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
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
	}
	return nil
}
