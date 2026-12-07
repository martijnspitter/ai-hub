package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// Isolation (#152, ADR-0029): the daemon runs the harness of a turn inside an OS sandbox, a process wrapper that
// limits reads, writes and network, and never runs such a turn unisolated: when the sandbox can't be set up the turn
// fails. A turn is isolated unless it is the owner's own work mode (the amendment to ADR-0029), so today every talk
// turn, and work for others once handoffs land (#173).
const (
	IsolationNone = "none"
	IsolationNono = "nono" // https://nono.sh: Seatbelt on macOS, Landlock on Linux
	IsolationSrt  = "srt"  // Anthropic's sandbox-runtime
)

// IsolationNames are the --isolation values.
var IsolationNames = []string{IsolationNone, IsolationNono, IsolationSrt}

// modelDomains are the model providers' hosts each harness may reach, besides the hub and Config.AllowDomains.
var modelDomains = map[string][]string{
	"claude-code": {"api.anthropic.com"},
	"pi":          {"api.anthropic.com", "api.openai.com", "generativelanguage.googleapis.com", "openrouter.ai"},
}

// systemReadDirs are what any program needs to run; those that don't exist on this OS are left out.
var systemReadDirs = []string{
	"/usr", "/bin", "/sbin", "/lib", "/lib64", "/System", "/opt/homebrew", "/private/etc", "/etc", "/dev", "/private/var/db/timezone",
	"/private/var/select", "/Library/Developer/CommandLineTools", // macOS: /bin/sh and git are shims that look these up
}

// nonoDefaultGroups are nono's own broad groups that a turn doesn't get (#183): on macOS system_read_macos grants
// reading /private and /Applications (so /tmp, /var/folders and /private/var), and writing /tmp and /var/folders;
// user_tools and homebrew_macos add more. The plan lists what a turn needs instead.
var nonoDefaultGroups = []string{"system_read_macos", "system_write_macos", "user_tools", "homebrew_macos"}

// sandboxPlan is what a sandboxed turn may touch.
type sandboxPlan struct {
	harnessBin string   // the harness's executable, resolved
	readDirs   []string // read-only
	readFiles  []string // read-only files: the agent token file
	writeDirs  []string // read and write: the turn's own home and, in work mode, its worktree
	domains    []string // hosts the network may reach (model providers, the hub, extras)
	openPorts  []string // loopback ports (a hub on this machine)
}

// planSandbox works out what the turn may touch. The harness gets its own HOME with its own config (never the
// owner's), the home folder or worktree it works in, and the agent token file.
func (d *Daemon) planSandbox(t execTurn, turnHome string) (sandboxPlan, error) {
	r := d.cfg.Recipe
	bin, err := exec.LookPath(r.Bin)
	if err != nil {
		return sandboxPlan{}, fmt.Errorf("can't find %s: %w", r.Bin, err)
	}
	p := sandboxPlan{harnessBin: bin}
	for _, dir := range systemReadDirs {
		if _, err := os.Stat(dir); err == nil {
			p.readDirs = append(p.readDirs, dir)
		}
	}
	p.readDirs = append(p.readDirs, programDirs(bin)...)
	for _, name := range []string{"node", "hub", "git", "gh"} { // the harness runs node; its sessions run hub (and git)
		if path, err := exec.LookPath(name); err == nil {
			p.readDirs = append(p.readDirs, programDirs(path)...)
		}
	}
	p.readDirs = append(p.readDirs, t.dir)
	if t.tokenFile != "" {
		p.readFiles = []string{t.tokenFile} // the session's own token, never the runner's
	} else if d.cfg.TokenFile != "" {
		p.readFiles = []string{d.cfg.TokenFile}
	}
	p.writeDirs = []string{turnHome}
	if t.mode == "work" {
		p.writeDirs = append(p.writeDirs, t.dir) // the session's own worktree
		p.readDirs = slices.DeleteFunc(p.readDirs, func(dir string) bool { return dir == t.dir })
	}
	p.domains = slices.Concat(modelDomains[r.Harness], d.cfg.AllowDomains)
	u, err := url.Parse(d.cfg.Server)
	if err != nil || u.Hostname() == "" {
		return sandboxPlan{}, fmt.Errorf("the hub's address %q isn't a URL", d.cfg.Server)
	}
	if ip := net.ParseIP(u.Hostname()); u.Hostname() == "localhost" || (ip != nil && ip.IsLoopback()) {
		port := u.Port()
		if port == "" {
			port = map[string]string{"https": "443"}[u.Scheme]
			if port == "" {
				port = "80"
			}
		}
		p.openPorts = append(p.openPorts, port)
	} else {
		p.domains = append(p.domains, u.Hostname())
	}
	p.readDirs, p.domains = uniq(p.readDirs), uniq(p.domains)
	return p, nil
}

// programDirs are the directories a program needs to read to run: where it is found, where its symlinks lead, and,
// for a package manager's install (…/node_modules/…), that install's root.
func programDirs(path string) []string {
	dirs := []string{filepath.Dir(path)}
	if i := strings.Index(path, "/pnpm/"); i >= 0 { // pnpm's shims start a node it keeps under its home
		dirs = append(dirs, path[:i+len("/pnpm")])
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return dirs
	}
	dirs = append(dirs, filepath.Dir(real))
	if i := strings.Index(real, "/node_modules/"); i >= 0 {
		dirs = append(dirs, real[:i])
	}
	// A versioned install (…/share/claude/versions/2.1.0, …/bin/node): its prefix.
	if i := strings.Index(real, "/share/"); i >= 0 {
		dirs = append(dirs, real[:i]+"/share/"+strings.SplitN(real[i+len("/share/"):], "/", 2)[0])
	}
	return dirs
}

func uniq(in []string) []string {
	var out []string
	for _, s := range in {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// nonoProfile is the nono profile file of a turn: nono's default groups that are broader than the plan removed (they
// don't exist on other platforms, where excluding them does nothing), and no working directory access.
func nonoProfile() []byte {
	raw, _ := json.Marshal(map[string]any{
		"meta":    map[string]string{"name": "hub-turn"},
		"groups":  map[string][]string{"exclude": nonoDefaultGroups},
		"workdir": map[string]string{"access": "none"},
	})
	return raw
}

// nonoCommand is the harness command run by nono: default-deny reads and writes except what the plan lists, and
// the network through nono's allowlisting proxy.
func (p sandboxPlan) nonoCommand(nono, profile string, inner []string) (string, []string) {
	out := []string{"run", "--silent", "--profile", profile}
	for _, dir := range p.readDirs {
		out = append(out, "--read", dir)
	}
	for _, file := range p.readFiles {
		out = append(out, "--read-file", file)
	}
	for _, dir := range p.writeDirs {
		out = append(out, "--allow", dir)
	}
	for _, domain := range p.domains {
		out = append(out, "--allow-domain", domain)
	}
	for _, port := range p.openPorts {
		out = append(out, "--open-port", port)
	}
	return nono, append(append(out, "--"), inner...)
}

// srtSettings is srt's settings file for the plan. srt reads everywhere unless told otherwise, so the user's whole
// home is denied and the plan's paths re-allowed. A hub on this machine is refused at start (HubIsLoopback): srt
// can only open every loopback port, not one.
func (p sandboxPlan) srtSettings(home string) ([]byte, error) {
	deny := []string{home}
	if lib := "/Library/Keychains"; dirExists(lib) {
		deny = append(deny, lib)
	}
	type network struct {
		AllowedDomains []string `json:"allowedDomains"`
		DeniedDomains  []string `json:"deniedDomains"`
	}
	type filesystem struct {
		DenyRead   []string `json:"denyRead"`
		AllowRead  []string `json:"allowRead"`
		AllowWrite []string `json:"allowWrite"`
		DenyWrite  []string `json:"denyWrite"`
	}
	return json.Marshal(struct {
		Network    network    `json:"network"`
		Filesystem filesystem `json:"filesystem"`
	}{
		network{AllowedDomains: slices.Clone(p.domains), DeniedDomains: []string{}},
		filesystem{
			DenyRead:   deny,
			AllowRead:  slices.Concat(p.readDirs, p.readFiles, p.writeDirs),
			AllowWrite: p.writeDirs,
			DenyWrite:  []string{},
		},
	})
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// shellQuote quotes s for sh: srt takes one command string.
func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

var errNoCredential = errors.New("no Claude Code credential for an isolated session")

func (d *Daemon) sandboxRoot() string {
	if d.cfg.SandboxRoot != "" {
		return d.cfg.SandboxRoot
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = os.TempDir()
	}
	return filepath.Join(cache, "ai-hub", "sandbox")
}

// isolating is whether the daemon wraps sessions in a sandbox at all (--isolation nono or srt).
func (d *Daemon) isolating() bool { return d.cfg.Isolation != "" && d.cfg.Isolation != IsolationNone }

// isolated is whether the turn runs in the sandbox: always when --isolation is set, except for the owner's own work
// mode, which is the owner using the harness directly (ADR-0029 amendment). Work mode for someone else (forOthers:
// the brief of an accepted handoff, #173) is isolated like everything else.
func (d *Daemon) isolated(mode string, forOthers bool) bool {
	return d.isolating() && (mode != "work" || forOthers)
}

// isolate wraps the harness command (args after its name) for a sandboxed turn: the program to run, its
// arguments and its environment, and a cleanup to run after the turn. The environment is built from scratch, not
// inherited: the harness gets a HOME of its own (persistent per harness, so its sessions resume), the hub's
// variables and its model credential, and nothing else of the daemon's.
func (d *Daemon) isolate(t execTurn, args []string, hubVars []string) (name string, argv, env []string, cleanup func(), err error) {
	cleanup = func() {}
	r := d.cfg.Recipe
	turnHome := filepath.Join(d.sandboxRoot(), r.Harness)
	if err = os.MkdirAll(turnHome, 0o700); err != nil {
		return "", nil, nil, cleanup, err
	}
	plan, err := d.planSandbox(t, turnHome)
	if err != nil {
		return "", nil, nil, cleanup, err
	}
	env = []string{
		"HOME=" + turnHome, "TMPDIR=" + filepath.Join(turnHome, "tmp"), "PATH=" + envValue(d.cfg.Env, "PATH"),
		"LANG=" + envValue(d.cfg.Env, "LANG"), "TERM=dumb",
	}
	if err = os.MkdirAll(filepath.Join(turnHome, "tmp"), 0o700); err != nil {
		return "", nil, nil, cleanup, err
	}
	env = append(env, hubVars...)
	var secrets []string // KEY=value pairs that must never appear in a process's arguments
	switch r.Harness {
	case "claude-code":
		if d.cfg.ClaudeCredential == "" {
			return "", nil, nil, cleanup, errNoCredential
		}
		// Claude Code's own login lives in the owner's keychain, which the sandbox can't (and mustn't) read. The
		// credential goes to the harness through a secret file (secretEnv below), never through an argument.
		env = append(env, "CLAUDE_CONFIG_DIR="+filepath.Join(turnHome, "claude"))
		secrets = append(secrets, d.cfg.ClaudeCredential)
	case "pi":
		dir := filepath.Join(turnHome, "pi")
		if err = os.MkdirAll(dir, 0o700); err != nil {
			return "", nil, nil, cleanup, err
		}
		release, aerr := d.acquirePiAuth(filepath.Join(dir, "auth.json"))
		if aerr != nil {
			return "", nil, nil, cleanup, aerr
		}
		cleanup = release // the copy lives only as long as some isolated pi turn does
		env = append(env, "PI_CODING_AGENT_DIR="+dir)
	}
	// The sandbox program runs with the daemon's own environment (it keeps its state under the real HOME and adds its
	// proxy settings for the harness); the harness inside it gets exactly env: env sets that and removes every other
	// variable of the daemon's, except proxy and certificate settings, which are the sandbox's.
	inner := []string{"/usr/bin/env"}
	for _, kv := range d.cfg.Env {
		k, _, _ := strings.Cut(kv, "=")
		if !sandboxOwnVar.MatchString(k) && !slices.ContainsFunc(env, func(e string) bool { return strings.HasPrefix(e, k+"=") }) {
			inner = append(inner, "-u", k)
		}
	}
	inner = slices.Concat(inner, env)
	if len(secrets) > 0 {
		// Arguments are visible to every process on the machine (ps), so secrets travel in a file only the owner can
		// read, inside the sandbox's own home: a shell loads it, deletes it, and becomes the harness.
		file, serr := writeSecretEnv(filepath.Join(turnHome, "tmp"), secrets)
		if serr != nil {
			cleanup()
			return "", nil, nil, func() {}, serr
		}
		prev := cleanup
		cleanup = func() { prev(); _ = os.Remove(file) }
		inner = append(inner, "/bin/sh", "-c", `set -a; . "$0"; set +a; rm -f "$0"; exec "$@"`, file)
	}
	inner = slices.Concat(inner, []string{plan.harnessBin}, args)
	env = slices.DeleteFunc(slices.Clone(d.cfg.Env), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		return slices.Contains(hubEnv, k) || k == "CLAUDE_CODE_OAUTH_TOKEN" || k == "ANTHROPIC_API_KEY"
	})
	switch d.cfg.Isolation {
	case IsolationNono:
		bin, lerr := exec.LookPath("nono")
		if lerr != nil {
			cleanup()
			return "", nil, nil, func() {}, fmt.Errorf("can't find nono: %w", lerr)
		}
		dir, merr := os.MkdirTemp("", "hub-nono-")
		if merr != nil {
			cleanup()
			return "", nil, nil, func() {}, merr
		}
		profile := filepath.Join(dir, "profile.json")
		if merr = os.WriteFile(profile, nonoProfile(), 0o600); merr != nil {
			cleanup()
			_ = os.RemoveAll(dir)
			return "", nil, nil, func() {}, merr
		}
		prev := cleanup
		cleanup = func() { prev(); _ = os.RemoveAll(dir) }
		name, argv = plan.nonoCommand(bin, profile, inner)
	case IsolationSrt:
		bin, lerr := exec.LookPath("srt")
		if lerr != nil {
			cleanup()
			return "", nil, nil, func() {}, fmt.Errorf("can't find srt: %w", lerr)
		}
		home, _ := os.UserHomeDir()
		settings, merr := plan.srtSettings(home)
		if merr != nil {
			cleanup()
			return "", nil, nil, func() {}, merr
		}
		dir, merr := os.MkdirTemp("", "hub-srt-")
		if merr != nil {
			cleanup()
			return "", nil, nil, func() {}, merr
		}
		file := filepath.Join(dir, "settings.json")
		if merr = os.WriteFile(file, settings, 0o600); merr != nil {
			cleanup()
			_ = os.RemoveAll(dir)
			return "", nil, nil, func() {}, merr
		}
		piAuthCleanup := cleanup
		cleanup = func() { piAuthCleanup(); _ = os.RemoveAll(dir) }
		quoted := make([]string, 0, len(inner))
		for _, a := range inner {
			quoted = append(quoted, shellQuote(a))
		}
		name, argv = bin, []string{"--settings", file, "-c", strings.Join(quoted, " ")}
	default:
		cleanup()
		return "", nil, nil, func() {}, fmt.Errorf("unknown isolation %q", d.cfg.Isolation)
	}
	return name, argv, env, cleanup, nil
}

// sandboxOwnVar are the variables a sandbox sets for the harness itself.
var sandboxOwnVar = regexp.MustCompile(`(?i)proxy|^(ssl_cert_file|node_extra_ca_certs|requests_ca_bundle|curl_ca_bundle)$|^(nono|srt)_`)

func envValue(env []string, name string) string {
	for _, kv := range slices.Backward(env) {
		if k, v, ok := strings.Cut(kv, "="); ok && k == name {
			return v
		}
	}
	return ""
}

// acquirePiAuth gives an isolated pi turn the copy of the owner's login at auth, and returns the release to run when
// the turn ends (safe to call more than once). Isolated pi turns of one daemon share the harness's persistent home
// (so pi's sessions resume), hence one auth.json: the copy is reference-counted, made by the first live turn and
// removed by the last, so a turn that ends never deletes the login of one still running (#480). A directory per turn
// would lose pi's sessions between turns, so it isn't an option. Turns that join a live copy keep it as it is, so a
// token pi refreshed meanwhile isn't overwritten. The refreshed token is not written back to the owner's login: that
// would widen what the sandbox may write outside itself, which is the owner's decision.
func (d *Daemon) acquirePiAuth(auth string) (release func(), err error) {
	d.authMu.Lock()
	defer d.authMu.Unlock()
	if d.authRefs == 0 {
		if err := copyPiAuth(d.cfg.Env, auth); err != nil {
			return nil, err
		}
	}
	d.authRefs++
	var once sync.Once
	return func() {
		once.Do(func() {
			d.authMu.Lock()
			defer d.authMu.Unlock()
			if d.authRefs--; d.authRefs == 0 {
				_ = os.Remove(auth)
			}
		})
	}, nil
}

// copyPiAuth copies the owner's pi login into the harness's own config dir, mode 0600; the sandbox never sees the
// owner's pi directory.
func copyPiAuth(env []string, dst string) error {
	src := envValue(env, "PI_CODING_AGENT_DIR")
	if src == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		src = filepath.Join(home, ".pi", "agent")
	}
	raw, err := os.ReadFile(filepath.Join(src, "auth.json"))
	if err != nil {
		return fmt.Errorf("pi's login: %w", err)
	}
	return os.WriteFile(dst, raw, 0o600)
}

// writeSecretEnv writes KEY=value pairs as a shell file (mode 0600) in dir, for a sandboxed harness to load: secrets
// never go into a process's arguments, where any process on the machine could read them.
func writeSecretEnv(dir string, pairs []string) (string, error) {
	f, err := os.CreateTemp(dir, "secrets-*.env")
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	if err := f.Chmod(0o600); err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	var b strings.Builder
	for _, kv := range pairs {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || k == "" {
			continue
		}
		b.WriteString(k + "=" + shellQuote(v) + "\n")
	}
	if _, err := f.WriteString(b.String()); err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// HubIsLoopback says whether the hub's URL is on this machine: 127.0.0.0/8, ::1, localhost, or a name that resolves
// only to loopback addresses. A name that doesn't resolve is not loopback (the hub is somewhere else, or down).
func HubIsLoopback(ctx context.Context, server string) (bool, error) {
	return hubIsLoopback(ctx, server, net.DefaultResolver.LookupIPAddr)
}

func hubIsLoopback(ctx context.Context, server string, lookup func(context.Context, string) ([]net.IPAddr, error)) (bool, error) {
	u, err := url.Parse(server)
	if err != nil || u.Hostname() == "" {
		return false, fmt.Errorf("the hub's address %q isn't a URL", server)
	}
	host := u.Hostname()
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true, nil
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback(), nil
	}
	addrs, err := lookup(ctx, host)
	if err != nil || len(addrs) == 0 {
		return false, nil
	}
	for _, a := range addrs {
		if !a.IP.IsLoopback() {
			return false, nil
		}
	}
	return true, nil
}
