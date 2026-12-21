// Package daemon is `hub daemon`: it turns the agent's inbox items into headless harness turns (#14, ADR-0006).
// For each item the agent's policy decides whether it may wake (request_wake, waiting on the owner's wake ask when
// it says ask_owner); then the item's thread gets one turn in its own session, started or resumed by a Recipe.
// It manages session lifecycle only: the hub stores and coordinates, the harness does the work.
package daemon

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/transcript"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/runner/setupcheck"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Config is how a daemon runs. Zero durations and counts take the defaults.
type Config struct {
	API       *client.ClientWithResponses // acts as the agent: built from an agent token, never the owner's
	Server    string                      // the hub's base URL, for woken sessions (HUB_SERVER)
	TokenFile string                      // a file holding the agent token, for woken sessions (HUB_TOKEN_FILE)
	Recipe    Recipe
	Home      string // the home folder: where talk sessions run; work sessions get a worktree of it when it is a git repo
	// Homes are several home folders, one per repo (#518); each wake picks one by the repo cascade. When set, Home and
	// Repo are not used.
	Homes []Home
	// ClaudePermissionMode is Claude Code's permission mode for work: acceptEdits (default, "") or bypassPermissions,
	// the owner's opt-in. It applies only to work mode, which is only ever the owner's own.
	ClaudePermissionMode string
	// Isolation (#152): none (default), nono or srt. Turns that aren't the owner's own work mode run inside that
	// sandbox, or don't run (fail closed). IsolationVersion is what the runner reports with it.
	Isolation        string
	IsolationVersion string
	AllowDomains     []string // hosts a sandboxed session may reach besides its model provider and the hub
	// ClaudeCredential is "CLAUDE_CODE_OAUTH_TOKEN=…" or "ANTHROPIC_API_KEY=…": Claude Code's login is in the owner's
	// keychain, out of a sandbox's reach, so a sandboxed Claude session gets this instead. Never logged.
	ClaudeCredential string
	SandboxRoot      string // the sandboxed harnesses' own homes; default <user cache dir>/ai-hub/sandbox
	// WorktreeRoot is where work sessions' worktrees live; default <user cache dir>/ai-hub/worktrees.
	WorktreeRoot string
	// ReposRoot is where the clones the daemon makes itself live (#603); default <user cache dir>/ai-hub/repos. CloneGrace
	// is how long a clone of a repo that left the org's list stays before it is deleted (default 7 days). CloneURLs, for
	// tests only, gives the URLs to clone a repo from (default: https, then ssh).
	ReposRoot  string
	CloneGrace time.Duration
	CloneURLs  func(repo string) []string
	// Transcripts is where the harnesses keep their transcripts on this machine (default: their own folders): the check
	// that a person-triggered turn said what it would do before it acted reads them (#608). Tests point it elsewhere.
	Transcripts transcript.Roots
	Env         []string // the environment woken sessions inherit (os.Environ()); hub credentials are replaced
	Holder      string   // this process's name on the hub's session holds; default hub-daemon@<host>/<pid>-<random>

	Model         string        // the model the agent's own turns run on (#175); "" for the harness's default
	SubAgentModel string        // the model its sub-agents run on; "" for the harness's default
	MaxSubAgents  int           // sub-agents that run at once on this machine; 0 (the default): the owner's swarm setting, read live (#770)
	SwarmPoll     time.Duration // how often it looks for sub-agents to start or stop (default 5s)
	// BeforeSubAgentWorktree, for tests only, runs before a sub-agent's worktree is made: it widens the window in which
	// a stop arrives while the sub-agent is still starting.
	BeforeSubAgentWorktree func()
	// BeforeSubAgentSession, for tests only, runs once a sub-agent is taken and before its session starts.
	BeforeSubAgentSession func()
	// CommandPoll is how often it looks for command invocations to take (default 5s). ExtensionDir says where on this machine an
	// extension the owner linked lives (hub extension link remembers it); nil: none is linked. The prompt is read from there.
	CommandPoll time.Duration
	// Viewers finds the programs that can show a session live (#706: `hub daemon` sets RexDetector{}.Detect; nil: none), at the
	// start and with every report. ViewPoll is how often it looks for view requests with a viewer (default 3s).
	Viewers      func(ctx context.Context) []Viewer
	ViewPoll     time.Duration
	ExtensionDir func(extensionID string) (dir string, ok bool)
	// BeforeHarness, for tests only, runs in a turn's goroutine just before the harness starts.
	BeforeHarness   func(threadID string)
	SwarmKeySkew    time.Duration // clock skew allowed between the hub and this machine when a sub-agent is matched to its lead's turn (default 5s)
	SwarmKeyFile    string        // where it remembers the swarm keys it issued (their SHA-256, and the raw key of a swarm at work; mode 0600), so a restart keeps them; "" keeps them in memory only
	MaxParallel     int           // turns that run at once, in different threads (default 2)
	FreshFor        time.Duration // resume a thread's session idle up to this long, else start a new one (default 12h)
	IdleSweep       time.Duration // how often the daemon ends the sessions it started that sat idle past FreshFor (default 10m; also at start)
	Hold            time.Duration // how long a hold on a session lasts; renewed while a turn runs (default 2m)
	Poll            time.Duration // the inbox long-poll (default 30s)
	StopPoll        time.Duration // how often a running turn looks for the owner's request to stop it (default 5s)
	LeadWakeBackoff time.Duration // the pause before a failed lead wake is tried again, doubled each time (default 5s)
	MaxAttempts     int           // failed turns for an item before the daemon gives up on it (default 3)
	Logger          *slog.Logger
	// LogHarnessOutput logs the last 2 KiB of a failed turn's harness output (hub daemon --debug). Off by default: the
	// output can hold anything, secrets included, and the runner doesn't redact (ADR-0012, #484).
	LogHarnessOutput bool

	// Usage limits (#340). LimitWindow is how long a usage window lasts (default 5h): a wait without a reset time is
	// capped at the end of the window of the first limited turn, and a reset further away asks the owner. LimitBackoff
	// is the first wait without a reset time (default 15m, doubled each time). LimitProbeGrace is how long the probe
	// turn that goes first after a limit runs without hitting it again before the others follow (default 1m).
	// LimitPoll is how often waiting turns look at the gate (default 30s). Now is the clock (default time.Now), for tests.
	LimitWindow     time.Duration
	LimitBackoff    time.Duration
	LimitProbeGrace time.Duration
	LimitPoll       time.Duration
	Now             func() time.Time
	// A lost connection (#572) is a pause, not a failure. ConnBackoff is the pause between probes of the hub (its public get_server_info)
	// (default 5s, 10s, 30s, 1m; the last repeats) and ConnProbe the probe (default: get_server_info). ClockCheck
	// is how often the daemon compares its wall and monotonic clocks (default 5s): a drift bigger than ClockJump
	// (default 30s) means the machine slept, and a turn that failed meanwhile was cut off by it. Clock is the clocks.
	ConnBackoff []time.Duration
	ConnProbe   func(ctx context.Context) error
	// ConnSleep waits before a session resumes after a cut-off (default: a real sleep). The wait follows ResumeBackoff
	// (default 5s, 10s, 30s, 1m; the last repeats) over a session's consecutive cut-offs, even when the hub answers at
	// once, and starts again at the first after a turn that wasn't cut off.
	ResumeBackoff []time.Duration
	ConnSleep     func(ctx context.Context, d time.Duration)
	ClockCheck    time.Duration
	ClockJump     time.Duration
	Clock         Clock
	// KeepAwake (#572) overrides the owner's keep-awake setting on the hub for this run: nil follows the hub, which has
	// it off until the owner turns it on. Inhibitor takes the idle-sleep assertion (default: the operating system's).
	KeepAwake *bool
	Inhibitor Inhibitor

	// SessionTokenDir is where a runner's per-session token files live (ADR-0034); default a private temporary directory.
	SessionTokenDir string
	TokenRenew      time.Duration // how often a running turn's session token is minted again (default 40m)

	// OnActivity, when set, is told what the daemon is doing whenever it changes (#707): how many turns run and why one
	// waits. `hub daemon run` shows it on its terminal (Program Status Protocol). It must not block.
	OnActivity func(Activity)

	// Runner, when set, makes the daemon report its status as a runner (#11): working while turns run, else idle,
	// every StatusEvery and whenever that changes, and offline when it stops. Needs a runner's token (RunnerTokens).
	Runner      *RunnerInventory
	StatusEvery time.Duration // default 30s: the hub marks a runner offline after 90s without a request
	// Setup (#798) checks this machine's setup for the hub (the hub skill, the harness, the daemon's service) at the start
	// and every SetupEvery (default 5m), and again after a turn failed; the runner reports the results, with Version, in
	// its inventory. Nil: it reports none. It must return ids, statuses and fixes only: the daemon drops every detail.
	Setup      func(ctx context.Context) []setupcheck.Result
	Version    string
	SetupEvery time.Duration
	RunnerID   string // the runner's id (run_…) when it runs as one: it resumes only the sessions it started

	// Repo is the repo sessions work in: the home folder's remote, normalised (github.com/acme/web-app; "" for none).
	// The hub records it on the sessions this daemon starts; woken sessions get it as HUB_REPO, so what they post
	// says where it came from (#139). A runner's Repo is one of its inventory's repos. Only with Home: Homes name their own.
	Repo string
}

func (c Config) withDefaults() Config {
	if c.MaxParallel <= 0 {
		c.MaxParallel = 2
	}
	if c.MaxSubAgents < 0 {
		c.MaxSubAgents = 0
	}
	if c.SwarmKeySkew <= 0 {
		c.SwarmKeySkew = 5 * time.Second
	}
	if c.CommandPoll <= 0 {
		c.CommandPoll = 5 * time.Second
	}
	if c.ViewPoll <= 0 {
		c.ViewPoll = 3 * time.Second
	}
	if c.SwarmPoll <= 0 {
		c.SwarmPoll = 5 * time.Second
	}
	if c.FreshFor <= 0 {
		c.FreshFor = 12 * time.Hour
	}
	if c.IdleSweep <= 0 {
		c.IdleSweep = 10 * time.Minute
	}
	if c.Hold <= 0 {
		c.Hold = 2 * time.Minute
	}
	if c.StopPoll <= 0 {
		c.StopPoll = 5 * time.Second
	}
	if c.Poll <= 0 {
		c.Poll = 30 * time.Second
	}
	if c.LeadWakeBackoff <= 0 {
		c.LeadWakeBackoff = 5 * time.Second
	}
	if c.MaxAttempts <= 0 {
		c.MaxAttempts = 3
	}
	if c.LimitWindow <= 0 {
		c.LimitWindow = DefaultLimitWindow
	}
	if c.LimitBackoff <= 0 {
		c.LimitBackoff = limitBackoff
	}
	if c.LimitProbeGrace <= 0 {
		c.LimitProbeGrace = time.Minute
	}
	if c.LimitPoll <= 0 {
		c.LimitPoll = 30 * time.Second
	}
	if len(c.ConnBackoff) == 0 {
		c.ConnBackoff = DefaultConnBackoff
	}
	if c.ClockCheck <= 0 {
		c.ClockCheck = 5 * time.Second
	}
	if c.ClockJump <= 0 {
		c.ClockJump = 30 * time.Second
	}
	if len(c.ResumeBackoff) == 0 {
		c.ResumeBackoff = DefaultConnBackoff
	}
	if c.ConnSleep == nil {
		c.ConnSleep = sleep
	}
	if c.Clock == nil {
		c.Clock = newSystemClock()
	}
	if c.TokenRenew <= 0 {
		c.TokenRenew = DefaultTokenRenew
	}
	if c.StatusEvery <= 0 {
		c.StatusEvery = 30 * time.Second
	}
	if c.Logger == nil {
		c.Logger = slog.New(slog.DiscardHandler)
	}
	if c.Holder == "" {
		host, _ := os.Hostname()
		c.Holder = fmt.Sprintf("hub-daemon@%s/%d-%s", host, os.Getpid(), uuid.NewString()[:8])
	}
	return c
}

// Daemon is one running hub daemon.
type Daemon struct {
	cfg   Config
	log   *slog.Logger
	slots chan struct{} // one per turn that may run at once
	subs  subAgentSlots // the sub-agents running here (guarded by mu, #175)

	keys             *swarmKeys // the swarm keys issued to owner work-mode turns (#175), with their own lock
	wt               worktrees  // the work sessions' git worktrees, with their own lock
	mu               sync.Mutex
	agent            string                        // the id of the agent the daemon acts as, once asked (guarded by mu)
	tracked          map[string]bool               // items taken and not yet settled: a redelivery of one starts nothing new
	modes            map[string]client.WakeMode    // the mode each admitted item wakes the agent in
	handoffs         map[string]bool               // items that are the brief of a handoff: their work mode is for someone else (#173)
	queuedDuringTurn map[string]bool               // inbox items that arrived while a turn of their thread ran (#367), until their turn starts
	threads          map[string]*threadQueue       // threads with items waiting for, or in, a turn
	attempts         map[string]int                // failed turns per item
	leadEnded        map[string]pendingWake        // sub-agents that ended and their lead hasn't been told of, by swarm key hash (#219)
	leadFails        map[string]int                // failed lead wakes in a row, by swarm key hash (#195)
	wakeTold         map[string]pendingWake        // what the lead wake turn running in a thread is about to be told
	leadWakes        map[string]bool               // swarms (key hash) with a lead wake waiting in a thread queue (#195)
	turns            int                           // turns running now: the runner is working while there are any
	subAgents        map[string]context.CancelFunc // sub-agents running here (#175), by swarm id and number, with what stops them
	commands         map[string]*commandRun        // command invocations taken and not yet run, by invocation id (guarded by mu)
	liveCommands     map[string]bool               // command invocations this process took and hasn't ended: its own runs, never "stopped" ones (guarded by mu)
	wg               sync.WaitGroup

	shared sharedFiles // files that live isolated turns share, like the copy of the owner's pi login (#480)

	limits limitGates        // the usage-limit gates (#340), with their own lock
	paused map[string]string // session id → why it waits (guarded by mu): its hold is renewed as waiting with this note
	root   context.Context   // Run's context, for what outlives a turn (guarded by mu)

	conn      connState          // the connection every turn waits on while it is lost (#572)
	awake     awakeState         // keeping the computer awake while a harness runs (#572)
	views     viewState          // the viewers found on this machine and the view requests taken (#706), with their own lock
	placed    placementState     // the folders the owner chose on the hub for this runner (#603), with their own lock
	managed   managedState       // the clones the daemon made itself for automatic placements (#603), with their own lock
	removeAll func(string) error // removes a folder tree: os.RemoveAll, a test stops it partway (#705)
	clock     clockSample        // the last reading of the wall and monotonic clocks
	sleeps    atomic.Int64       // times the machine slept since the daemon started

	tokenDirOnce sync.Once // the directory of the sessions' token files, made at the first one
	tokenDir     string
	tokenDirErr  error
	ownTokenDir  bool // the daemon made it (a temporary directory) and removes it when it stops

	turnsChanged chan struct{} // signals the status reporter that turns started or ended
	setup        setupState    // the machine's setup checks (#798), with their own lock
}

// threadQueue is a thread's approved items, waiting for its next turn. One turn at a time per thread: items that
// arrive during a turn wait for the next one, which resumes the same session.
type threadQueue struct {
	items   []client.InboxItem
	running bool
	turning bool // a turn of the thread runs now: items that arrive meanwhile are read first by the next one (#367)
}

// New creates a daemon.
func New(cfg Config) *Daemon {
	cfg = cfg.withDefaults()
	d := &Daemon{
		cfg: cfg, log: cfg.Logger.With("harness", cfg.Recipe.Harness), slots: make(chan struct{}, cfg.MaxParallel),
		subAgents: map[string]context.CancelFunc{}, tracked: map[string]bool{}, modes: map[string]client.WakeMode{}, handoffs: map[string]bool{}, threads: map[string]*threadQueue{}, queuedDuringTurn: map[string]bool{}, attempts: map[string]int{}, leadWakes: map[string]bool{}, leadEnded: map[string]pendingWake{}, leadFails: map[string]int{}, wakeTold: map[string]pendingWake{}, turnsChanged: make(chan struct{}, 1),
		limits: newLimitGates(), paused: map[string]string{}, conn: newConnState(),
	}
	d.awake.override = cfg.KeepAwake
	d.keys = newSwarmKeys(cfg.SwarmKeyFile, cfg.SwarmKeySkew, d.now, d.log)
	d.wt = worktrees{root: cfg.WorktreeRoot, log: d.log}
	d.keys.loadSwarmKeys()
	d.removeAll = os.RemoveAll
	d.setup.again = make(chan struct{}, 1)
	return d
}

// baseCtx is Run's context, for work that outlives a turn: Background before Run.
func (d *Daemon) baseCtx() context.Context {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.root == nil {
		return context.Background()
	}
	return d.root
}

// errStop ends Run: the hub refused the daemon's credentials.
var errStop = errors.New("stop")

// Run takes items from the agent's inbox until ctx is cancelled, then waits for running turns to end (cancelling
// ctx stops them). It fails at once when the hub refuses the token.
func (d *Daemon) Run(ctx context.Context) error {
	// Every way out of Run, an error included, cancels what runs under it: the turns' harness process groups get
	// SIGTERM, then SIGKILL (stopGroupGrace), instead of outliving the daemon.
	ctx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()
	d.log.InfoContext(ctx, "hub daemon running", "holder", d.cfg.Holder, "max_parallel", d.cfg.MaxParallel, "homes", len(d.homes()))
	stopReporting := func() {}
	if d.cfg.Runner != nil {
		d.report(ctx, d.presence()) // before the first turn: its sessions' repo must be in the reported inventory
		reportCtx, cancel := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() {
			defer close(done)
			d.guard("report status", func() { d.reportStatus(reportCtx) })
		}()
		stopReporting = func() { cancel(); <-done }
	}
	swarmCtx, stopSwarms := context.WithCancel(ctx) // also ends when Run returns, e.g. when the hub refuses the token
	defer func() {
		stopSwarms()
		cancelRun()
		d.wg.Wait()
		d.releaseAwake()
		stopReporting()
		d.removeTokenDir()
		d.log.Info("hub daemon stopped")
	}()
	d.mu.Lock()
	d.root = ctx
	d.mu.Unlock()
	d.restoreLimits(ctx)
	d.endIdleSessions(ctx)
	d.cleanWorktrees(ctx)
	d.cleanTrash(ctx)
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		d.guard("watch swarms", func() { d.watchSwarms(swarmCtx) })
	}()
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		d.guard("watch commands", func() { d.watchCommands(swarmCtx) })
	}()
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		d.guard("watch view requests", func() { d.watchViews(swarmCtx) })
	}()
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		d.guard("watch for sleep", func() { d.watchSleep(swarmCtx) })
	}()
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		d.guard("sweep idle sessions", func() { d.sweepIdleSessions(swarmCtx) })
	}()
	retry := time.Second
	for ctx.Err() == nil {
		it, err := d.next(ctx)
		switch {
		case errors.Is(err, errStop) && d.cfg.Runner != nil, errors.Is(err, ErrRunnerRefused):
			return fmt.Errorf("the hub refused this runner (revoked, or its owner deactivated): register it again with hub daemon login")
		case errors.Is(err, errStop):
			return fmt.Errorf("the hub refused the agent token: mint a new one with hub agent token")
		case err != nil && ctx.Err() == nil:
			d.log.WarnContext(ctx, "inbox poll failed; retrying", "error", err, "in", retry)
			sleep(ctx, retry)
			retry = min(retry*2, 30*time.Second)
			continue
		case it == nil:
			retry = time.Second
			continue
		}
		retry = time.Second
		d.mu.Lock()
		seen := d.tracked[it.Id]
		d.tracked[it.Id] = true
		d.mu.Unlock()
		if seen {
			continue // a redelivery of an item we already work on: its lease ran out while it waited
		}
		d.wg.Add(1)
		go func() {
			defer d.wg.Done()
			d.guard("admit", func() { d.admit(ctx, *it) })
		}()
	}
	return nil
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

// next long-polls the inbox for an item; nil when none arrived.
func (d *Daemon) next(ctx context.Context) (*client.InboxItem, error) {
	wait := int(d.cfg.Poll.Seconds())
	resp, err := d.cfg.API.NextInboxItemWithResponse(ctx, &client.NextInboxItemParams{Wait: &wait})
	switch {
	case err != nil:
		return nil, err
	case resp.JSON200 != nil:
		return resp.JSON200, nil
	case resp.StatusCode() == client.StatusNoContent:
		return nil, nil
	case resp.StatusCode() == client.StatusUnauthorized:
		return nil, errStop
	}
	return nil, problemError("next_inbox_item", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
}

func problemError(op string, status int, p *client.Problem) error {
	if p == nil {
		return fmt.Errorf("%s: status %d", op, status)
	}
	return fmt.Errorf("%s: %s (%s)", op, p.Title, p.Code)
}

// settle forgets an item: a later delivery of it is new work.
func (d *Daemon) settle(id string) {
	d.mu.Lock()
	delete(d.tracked, id)
	delete(d.modes, id)
	delete(d.handoffs, id)
	d.mu.Unlock()
}

// admit asks whether the agent may wake for the item (ADR-0008) and queues it for its thread's next turn when it
// may. An item whose wake-up is denied is dismissed: the hub has told its author. While an owner's answer is
// pending, the item waits here and other threads keep flowing.
func (d *Daemon) admit(ctx context.Context, it client.InboxItem) {
	log := d.log.With("item", it.Id, "thread", it.ThreadId)
	mode, forOthers, approved, err := d.wake(ctx, it)
	switch {
	case ctx.Err() != nil:
		return // shutting down: the item's lease runs out and it comes back after a restart
	case err != nil:
		log.WarnContext(ctx, "wake request failed; the item comes back when its lease expires", "error", err)
		d.settle(it.Id)
	case !approved:
		log.InfoContext(ctx, "wake-up denied; dismissing the item")
		d.transition(ctx, it.Id, "dismiss")
		d.settle(it.Id)
	default:
		d.mu.Lock()
		d.modes[it.Id] = mode
		d.handoffs[it.Id] = forOthers
		d.mu.Unlock()
		d.enqueue(ctx, it)
	}
}

// wake decides the mode the item wakes the agent in, whether that work is for someone else, and whether it may. It
// asks for talk mode first and, when that is approved because the owner (or the agent) wrote the message (#68, #171),
// for work mode: the owner's own message gets the harness's full rights, anyone else's stays talk mode. The brief of
// a handoff the owner accepted (#173) is approved for talk, and for work when it was accepted as work: that is work
// for someone else, which runs only isolated, so without --isolation it stays talk mode. A refused work mode falls
// back to talk.
func (d *Daemon) wake(ctx context.Context, it client.InboxItem) (mode client.WakeMode, forOthers, approved bool, err error) {
	w, approved, err := d.requestWake(ctx, it, client.WakeModeTalk)
	if err != nil || !approved {
		return client.WakeModeTalk, false, false, err
	}
	switch w.Reason {
	case client.WakeRequestReasonOwnTrigger:
		if work, ok, err := d.requestWake(ctx, it, client.WakeModeWork); err == nil && ok && work.Reason == client.WakeRequestReasonOwnTrigger {
			return client.WakeModeWork, false, true, nil
		}
	case client.WakeRequestReasonHandoff:
		if !d.isolating() {
			return client.WakeModeTalk, false, true, nil
		}
		if work, ok, err := d.requestWake(ctx, it, client.WakeModeWork); err == nil && ok && work.Reason == client.WakeRequestReasonHandoff {
			return client.WakeModeWork, true, true, nil
		}
	}
	return client.WakeModeTalk, false, true, nil
}

// requestWake requests a wake-up for the item in mode and, when the owner is asked, waits for the answer.
func (d *Daemon) requestWake(ctx context.Context, it client.InboxItem, mode client.WakeMode) (*client.WakeRequest, bool, error) {
	resp, err := d.cfg.API.RequestWakeWithResponse(ctx, &client.RequestWakeParams{IdempotencyKey: "wake-" + it.Id + "-" + string(mode)},
		client.RequestWakeRequest{ItemId: it.Id, Mode: mode})
	if err != nil {
		return nil, false, err
	}
	if resp.JSON200 == nil {
		return nil, false, problemError("request_wake", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
	}
	w := resp.JSON200
	switch w.Decision {
	case client.WakeRuleAuto:
		return w, true, nil
	case client.WakeRuleDeny:
		return w, false, nil
	}
	if w.Ask == nil && w.Reason == client.WakeRequestReasonNoRunner {
		// The message is older than the hub still asks the owner about (#167): don't wake for it.
		d.log.InfoContext(ctx, "not waking: the hub no longer asks the owner about this item", "item", it.Id)
		return w, false, nil
	}
	if w.Ask == nil {
		return w, false, fmt.Errorf("request_wake: ask_owner without an ask")
	}
	d.log.InfoContext(ctx, "waiting for the owner's approval", "item", it.Id, "ask", w.Ask.Id)
	ask := *w.Ask
	for ask.State == client.AskStateOpen {
		wait := 60
		r, err := d.cfg.API.GetAskWithResponse(ctx, ask.Id, &client.GetAskParams{Wait: &wait})
		if err != nil {
			if ctx.Err() != nil {
				return w, false, err
			}
			d.log.WarnContext(ctx, "waiting for the wake ask failed; retrying", "ask", ask.Id, "error", err)
			sleep(ctx, 5*time.Second)
			continue
		}
		if r.JSON200 == nil {
			return w, false, problemError("get_ask", r.StatusCode(), r.ApplicationproblemJSONDefault)
		}
		ask = *r.JSON200
	}
	// approve wakes in the requested mode (talk), approve_talk in talk mode, approve_thread too (and grants the
	// thread's follow-ups from the same sender, #156); deny or no answer in time: no wake-up.
	approved := ask.Answer != nil && (*ask.Answer == "approve" || *ask.Answer == "approve_talk" || *ask.Answer == "approve_thread")
	return w, ask.State == client.AskStateAnswered && approved, nil
}

// transition moves an item along (ack, done or dismiss), logging failures: the item stays open, nothing is lost.
func (d *Daemon) transition(ctx context.Context, id, to string) {
	var (
		status int
		p      *client.Problem
		err    error
	)
	key := to + "-" + id
	switch to {
	case "ack":
		var r *client.AckInboxItemResponse
		if r, err = d.cfg.API.AckInboxItemWithResponse(ctx, id, &client.AckInboxItemParams{IdempotencyKey: key}); err == nil && r.JSON200 == nil {
			status, p = r.StatusCode(), r.ApplicationproblemJSONDefault
		}
	case "done":
		var r *client.CompleteInboxItemResponse
		if r, err = d.cfg.API.CompleteInboxItemWithResponse(ctx, id, &client.CompleteInboxItemParams{IdempotencyKey: key}); err == nil && r.JSON200 == nil {
			status, p = r.StatusCode(), r.ApplicationproblemJSONDefault
		}
	case "dismiss":
		var r *client.DismissInboxItemResponse
		if r, err = d.cfg.API.DismissInboxItemWithResponse(ctx, id, &client.DismissInboxItemParams{IdempotencyKey: key}); err == nil && r.JSON200 == nil {
			status, p = r.StatusCode(), r.ApplicationproblemJSONDefault
		}
	}
	if err == nil && status != 0 {
		err = problemError(to+"_inbox_item", status, p)
	}
	if err != nil {
		d.log.WarnContext(ctx, "couldn't update the inbox item", "item", id, "to", to, "error", err)
	}
}

// enqueue adds an approved item to its thread's queue and starts the thread's worker if none runs.
func (d *Daemon) enqueue(ctx context.Context, it client.InboxItem) {
	d.mu.Lock()
	defer d.mu.Unlock()
	q := d.threads[it.ThreadId]
	if q == nil {
		q = &threadQueue{}
		d.threads[it.ThreadId] = q
	}
	q.items = append(q.items, it)
	if q.turning {
		d.queuedDuringTurn[it.Id] = true
	}
	if q.running {
		return
	}
	q.running = true
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		d.guard("work", func() { d.work(ctx, it.ThreadId) })
	}()
}

// work runs the thread's turns, one at a time, while it has items: each turn takes every item queued so far.
func (d *Daemon) work(ctx context.Context, threadID string) {
	for {
		// Answers come in a burst, as the owner answers one card after another (#341): a short wait lets them share
		// the turn that names them all, instead of waking the agent once per answer.
		if d.firstIsAnswer(threadID) {
			sleep(ctx, answerGrace)
		}
		select {
		case d.slots <- struct{}{}:
		case <-ctx.Done():
			d.stopWorking(threadID)
			return
		}
		d.mu.Lock()
		q := d.threads[threadID]
		batch, rest := takeBatch(q.items)
		q.items = rest
		for _, it := range batch {
			if hash, ok := leadWakeHash(it.Id); ok {
				delete(d.leadWakes, hash)
			}
		}
		if len(batch) == 0 {
			q.running = false
			delete(d.threads, threadID)
			d.mu.Unlock()
			<-d.slots
			return
		}
		q.turning = true
		d.mu.Unlock()
		d.guard("turn", func() { d.turn(ctx, threadID, batch) }) // a panic fails this turn, not the loop or the daemon
		d.mu.Lock()
		q.turning = false
		d.mu.Unlock()
		<-d.slots
	}
}

// answerGrace is how long a turn that wakes for an answer waits for the answers that follow it (#341).
const answerGrace = time.Second

// firstIsAnswer says whether the thread's next turn starts with an item that answers an ask.
func (d *Daemon) firstIsAnswer(threadID string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	q := d.threads[threadID]
	return q != nil && len(q.items) > 0 && q.items[0].Message.Answers != nil
}

// takeBatch splits off the items for the next turn: those of the first item's kind, in order. A lead wake (#195) never
// shares a turn with an inbox item, so the key of its swarm never reaches a turn that woke for someone's message.
func takeBatch(items []client.InboxItem) (batch, rest []client.InboxItem) {
	if len(items) == 0 {
		return nil, nil
	}
	if _, ok := commandInvocationID(items[0].Id); ok {
		return items[:1], items[1:] // a command runs alone: its own prompt, its own token
	}
	_, wake := leadWakeHash(items[0].Id)
	for _, it := range items {
		if _, isCommand := commandInvocationID(it.Id); isCommand {
			rest = append(rest, it)
		} else if _, w := leadWakeHash(it.Id); w == wake {
			batch = append(batch, it)
		} else {
			rest = append(rest, it)
		}
	}
	return batch, rest
}

func (d *Daemon) stopWorking(threadID string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.threads, threadID)
}

// outcome is how a turn went.
type outcome int

const (
	turnDone    outcome = iota // the harness exited 0
	turnFailed                 // it didn't
	turnBusy                   // another process holds the thread's session
	turnStopped                // the owner stopped it (#191): its items are done, not retried
)

// turn runs one turn of the thread's session for the items, then settles them: done after a successful turn;
// after a failed or busy one they come back when their lease expires, until MaxAttempts failed turns.
func (d *Daemon) turn(ctx context.Context, threadID string, items []client.InboxItem) {
	log := d.log.With("thread", threadID, "items", len(items))
	if _, ok := leadWakeHash(items[0].Id); ok {
		d.leadWakeTurn(ctx, threadID, items)
		return
	}
	if _, ok := commandInvocationID(items[0].Id); ok {
		d.commandTurn(ctx, threadID, items)
		return
	}
	d.countTurn(1)
	mode, forOthers := d.modeOf(items)
	res, err := d.runTurn(ctx, threadID, items, mode, forOthers)
	for res == turnFailed && d.lostConnection(ctx, err) {
		// The hub went away before the harness could run (#572): not a failed attempt. Wait for it, then try again.
		log.WarnContext(ctx, "the turn failed because the hub is unreachable; waiting for it", "error", err)
		if d.connWait(ctx, d.turnClass(threadID, false), nil) != nil {
			break
		}
		res, err = d.runTurn(ctx, threadID, items, mode, forOthers)
	}
	d.countTurn(-1)
	if ctx.Err() != nil {
		return // shutting down: the items' leases run out and they come back after a restart
	}
	if mode == client.WakeModeWork {
		d.cleanWorktrees(ctx)
	}
	switch res {
	case turnDone:
		log.InfoContext(ctx, "turn done")
		for _, it := range items {
			d.transition(ctx, it.Id, "done")
			d.settle(it.Id)
		}
	case turnStopped:
		log.InfoContext(ctx, "turn stopped by the owner")
		for _, it := range items {
			d.transition(ctx, it.Id, "done")
			d.settle(it.Id)
		}
	case turnBusy:
		log.InfoContext(ctx, "another process holds the thread's session; leaving its items for later")
		for _, it := range items {
			d.settle(it.Id)
		}
	case turnFailed:
		d.recheckSetup() // the harness may not start any more (#798)
		for _, it := range items {
			d.mu.Lock()
			d.attempts[it.Id]++
			n := d.attempts[it.Id]
			d.mu.Unlock()
			if n >= d.cfg.MaxAttempts {
				log.ErrorContext(ctx, "giving up on the item after failed turns; it stays in the inbox as acked", append([]any{"item", it.Id, "attempts", n}, d.turnFailureAttrs(err)...)...)
				d.transition(ctx, it.Id, "ack")
			} else {
				log.WarnContext(ctx, "turn failed; the item comes back when its lease expires", append([]any{"item", it.Id, "attempt", n}, d.turnFailureAttrs(err)...)...)
			}
			d.settle(it.Id)
		}
	}
}

// modeOf is the mode a turn for these items runs in: work only when every item woke the agent in work mode. The
// work is for someone else (it must run isolated) when any item is the brief of a handoff.
func (d *Daemon) modeOf(items []client.InboxItem) (mode client.WakeMode, forOthers bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	mode = client.WakeModeWork
	for _, it := range items {
		if d.modes[it.Id] != client.WakeModeWork {
			mode = client.WakeModeTalk
		}
		forOthers = forOthers || d.handoffs[it.Id]
	}
	return mode, forOthers && mode == client.WakeModeWork
}

// countTurn records that a turn started (1) or ended (-1), for the runner's status.
func (d *Daemon) countTurn(delta int) {
	d.mu.Lock()
	d.turns += delta
	d.mu.Unlock()
	d.signalStatus()
	d.activityChanged()
}

func ptr[T any](v T) *T { return &v }
