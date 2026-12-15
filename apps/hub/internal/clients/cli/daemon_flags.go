package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/pflag"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/daemon"
)

// daemonFlags are hub daemon's settings: the bare command, start and run take the same flags. Each flag can also come
// from an environment variable and from daemon.env (#686), in that order: a flag, else the environment, else the saved
// settings, else its default.
type daemonFlags struct {
	fs                                                                                                *pflag.FlagSet
	harness, bin, workdir, permissionMode, isolation, claudeTokenFile, reposDir, model, subAgentModel string
	homes, allowDomains                                                                               []string
	maxParallel, maxSubAgents                                                                         int
	limitWindow, freshFor                                                                             time.Duration
	keepAwake, debug                                                                                  bool
}

// daemonSetting ties a flag to the variable that sets it, in the environment and in daemon.env.
type daemonSetting struct {
	flag, env string
	own       bool // read with a check of its own (limit-window, keep-awake), not by setting the flag
}

// The homes are settings too: HUB_DAEMON_HOMES (and the older HUB_DAEMON_HOME), and HUB_DAEMON_DEFAULT_HOME, the folder
// a daemon started without a home works from (the working directory of hub daemon start).
const (
	envHomes       = "HUB_DAEMON_HOMES"
	envHome        = "HUB_DAEMON_HOME"
	envDefaultHome = "HUB_DAEMON_DEFAULT_HOME"
)

var daemonSettings = []daemonSetting{
	{flag: "harness", env: "HUB_DAEMON_HARNESS"},
	{flag: "harness-bin", env: "HUB_DAEMON_HARNESS_BIN"},
	{flag: "repos-dir", env: "HUB_DAEMON_REPOS_DIR"},
	{flag: "claude-permission-mode", env: "HUB_DAEMON_CLAUDE_PERMISSION_MODE"},
	{flag: "isolation", env: "HUB_DAEMON_ISOLATION"},
	{flag: "claude-token-file", env: "HUB_DAEMON_CLAUDE_TOKEN_FILE"},
	{flag: "isolation-allow-domain", env: "HUB_DAEMON_ISOLATION_ALLOW_DOMAINS"},
	{flag: "model", env: "HUB_DAEMON_MODEL"},
	{flag: "sub-agent-model", env: "HUB_DAEMON_SUB_AGENT_MODEL"},
	{flag: "max-sub-agents", env: "HUB_DAEMON_MAX_SUB_AGENTS"},
	{flag: "max-parallel", env: "HUB_DAEMON_MAX_PARALLEL"},
	{flag: "fresh-for", env: "HUB_DAEMON_FRESH_FOR"},
	{flag: "debug", env: "HUB_DAEMON_DEBUG"},
	{flag: "limit-window", env: "HUB_DAEMON_LIMIT_WINDOW", own: true},
	{flag: "keep-awake", env: "HUB_DAEMON_KEEP_AWAKE", own: true},
}

func bindDaemonFlags(fs *pflag.FlagSet) *daemonFlags {
	f := &daemonFlags{fs: fs}
	fs.StringVar(&f.harness, "harness", daemon.Pi.Harness, "the harness to run: "+strings.Join(daemon.HarnessNames(), " or ")+" (env HUB_DAEMON_HARNESS)")
	fs.StringVar(&f.bin, "harness-bin", "", "path to the harness's executable (env HUB_DAEMON_HARNESS_BIN; default: pi or claude on PATH)")
	fs.StringArrayVar(&f.homes, "home", nil, "your agent's home folder: where it works from; repeat it for one folder per repo, the first is the default "+
		"(env HUB_DAEMON_HOME, or HUB_DAEMON_HOMES comma-separated; --workdir is the old name)")
	fs.StringVar(&f.reposDir, "repos-dir", "", "a folder whose direct children that are git repos are homes too, after the --home folders (env HUB_DAEMON_REPOS_DIR)")
	fs.StringVar(&f.permissionMode, "claude-permission-mode", "",
		"Claude Code's permission mode in work mode: acceptEdits (default) or bypassPermissions (env HUB_DAEMON_CLAUDE_PERMISSION_MODE)")
	fs.StringVar(&f.workdir, "workdir", "", "the old name of --home")
	_ = fs.MarkHidden("workdir")
	fs.StringVar(&f.isolation, "isolation", daemon.IsolationNone,
		"wrap sessions that aren't your own work mode in a sandbox: "+strings.Join(daemon.IsolationNames, ", ")+"; srt is refused when the hub is on this machine (env HUB_DAEMON_ISOLATION)")
	fs.StringVar(&f.claudeTokenFile, "claude-token-file", "",
		"with --isolation and claude-code: a file holding the token from `claude setup-token` (or an API key) (env HUB_DAEMON_CLAUDE_TOKEN_FILE)")
	fs.StringSliceVar(&f.allowDomains, "isolation-allow-domain", nil,
		"a host sandboxed sessions may reach besides their model provider and the hub (repeatable; env HUB_DAEMON_ISOLATION_ALLOW_DOMAINS)")
	fs.StringVar(&f.model, "model", "", "the model your agent's own sessions run on, as the harness names it (env HUB_DAEMON_MODEL; default: the harness's own)")
	fs.StringVar(&f.subAgentModel, "sub-agent-model", "",
		"the model its sub-agents run on, as the harness names it, e.g. a cheaper one (env HUB_DAEMON_SUB_AGENT_MODEL; default: the harness's own)")
	fs.IntVar(&f.maxSubAgents, "max-sub-agents", 0,
		"sub-agents that may run at once on this machine (env HUB_DAEMON_MAX_SUB_AGENTS; default: your owner's setting in My agent → Swarm settings, 4 until they choose one, read live)")
	fs.IntVar(&f.maxParallel, "max-parallel", 2, "threads that may run a turn at once (env HUB_DAEMON_MAX_PARALLEL)")
	fs.DurationVar(&f.limitWindow, "limit-window", daemon.DefaultLimitWindow,
		"how long the model's usage window lasts: a wait for a usage limit with no reset time is capped at its end, a reset further away asks you (env HUB_DAEMON_LIMIT_WINDOW)")
	fs.BoolVar(&f.keepAwake, "keep-awake", false,
		"keep this computer awake while a turn runs, whatever your runner's setting says; --keep-awake=false never does (env HUB_DAEMON_KEEP_AWAKE; default: follow the setting, off until you turn it on)")
	fs.DurationVar(&f.freshFor, "fresh-for", 12*time.Hour, "resume a thread's session idle up to this long, else start a new one (env HUB_DAEMON_FRESH_FOR)")
	fs.BoolVar(&f.debug, "debug", false, "also log the last 2 KiB of a failed turn's harness output (it can hold secrets: off by default; env HUB_DAEMON_DEBUG)")
	return f
}

// fromEnv fills the flags not given from the environment (getenv also reads daemon.env). limit-window and keep-awake
// keep their own checks, in runDaemon.
func (f *daemonFlags) fromEnv(getenv func(string) string) error {
	for _, s := range daemonSettings {
		v := getenv(s.env)
		if s.own || v == "" || f.fs.Changed(s.flag) {
			continue
		}
		if err := f.fs.Set(s.flag, v); err != nil {
			return &exitError{code: ExitConfig, msg: s.env + "=" + v + " isn't a valid --" + s.flag + ": " + err.Error(), hint: "fix or unset " + s.env}
		}
	}
	return nil
}

// settings are what daemon.env records for hub daemon start, after fromEnv: every setting given (flag, environment or
// the saved file), the server and the homes (the working directory when none is named). Never the PATH or anything else
// of the shell: the service runs in the login shell (#710).
func (f *daemonFlags) settings(getenv func(string) string, server, cwd string) (map[string]string, error) {
	out := map[string]string{"HUB_SERVER": server}
	for _, s := range daemonSettings {
		v := getenv(s.env)
		if f.fs.Changed(s.flag) {
			v = f.fs.Lookup(s.flag).Value.String()
			if s.flag == "isolation-allow-domain" {
				v = strings.Join(f.allowDomains, ",")
			}
		}
		if v != "" {
			out[s.env] = v
		}
	}
	out["HUB_DAEMON_HARNESS"] = f.harness // always: the service must run the harness chosen now
	for _, key := range []string{"HUB_DAEMON_HARNESS_BIN", "HUB_DAEMON_REPOS_DIR", "HUB_DAEMON_CLAUDE_TOKEN_FILE"} {
		if v := out[key]; v != "" && strings.ContainsRune(v, filepath.Separator) {
			out[key] = absPath(v)
		}
	}
	homes := f.homes
	if f.workdir != "" {
		homes = []string{f.workdir}
	}
	if len(homes) == 0 {
		homes = append(splitEnv(getenv, envHomes), splitEnv(getenv, envHome)...)
	}
	var abs []string
	for _, h := range homes {
		if a := absPath(h); !slices.Contains(abs, a) {
			abs = append(abs, a)
		}
	}
	switch {
	case len(abs) > 0:
		out[envHomes] = strings.Join(abs, ",")
	case out["HUB_DAEMON_REPOS_DIR"] == "":
		out[envDefaultHome] = absPath(envOr(getenv, envDefaultHome, cwd))
	}
	for k, v := range out {
		if strings.ContainsAny(v, "\n\r\x00") {
			return nil, &exitError{code: ExitUsage, msg: k + " has a line break: daemon.env can't hold it"}
		}
	}
	return out, nil
}

func absPath(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}

// lookPathIn finds bin on path (a PATH value), like exec.LookPath does on the process's own.
func lookPathIn(bin, path string) (string, error) {
	if strings.ContainsRune(bin, filepath.Separator) {
		if isExecutable(bin) {
			return bin, nil
		}
		return "", fmt.Errorf("%s isn't an executable file", bin)
	}
	for _, dir := range filepath.SplitList(path) {
		if dir == "" {
			continue
		}
		if p := filepath.Join(dir, bin); isExecutable(p) {
			return p, nil
		}
	}
	return "", fmt.Errorf("%s isn't on the PATH", bin)
}

func isExecutable(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir() && info.Mode().Perm()&0o111 != 0
}
