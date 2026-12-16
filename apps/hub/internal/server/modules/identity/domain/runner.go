package domain

import (
	"encoding/base64"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Runners (#11, ADR-0006): the machines that run an agent's sessions. The owner registers one with its Ed25519
// public key (`hub daemon login`); the runner then trades signed assertions for short-lived agent tokens, reports
// its presence and inventory, and stops working the moment it is revoked.

// Runner event types.
const (
	TypeRunnerRegistered        = "runner.registered"
	TypeRunnerPresenceChanged   = "runner.presence_changed"
	TypeRunnerInventoryReported = "runner.inventory_reported"
	TypeRunnerRevoked           = "runner.revoked"
	TypeRunnerKeepAwakeSet      = "runner.keep_awake_set"
	TypeRunnerKeepingAwake      = "runner.keeping_awake_changed"
	TypeRepoDiscovered          = "repo.discovered"
)

// Presence of a runner, and of an agent through its runners.
const (
	PresenceWorking = "working" // connected, running at least one turn
	PresenceIdle    = "idle"    // connected, nothing running
	PresenceOffline = "offline" // not connected
)

// Inventory limits.
const (
	MaxRunnerHarnesses = 20
	MaxRunnerRepos     = 200
	MaxRunnerViewers   = 5
)

// RunnerRegistered records that an owner registered a runner for their personal agent with its public key.
type RunnerRegistered struct {
	RunnerID  string `json:"runner_id"`
	AgentID   string `json:"agent_id"`
	UserID    string `json:"user_id"`
	Name      string `json:"name"`
	PublicKey string `json:"public_key"` // Ed25519, base64url without padding
}

// EventType implements kernel.Event.
func (RunnerRegistered) EventType() string { return TypeRunnerRegistered }

// RunnerPresenceChanged records that a runner connected (idle or working), changed between them, or disconnected
// (offline: it said so, it stopped reporting, or it was revoked).
type RunnerPresenceChanged struct {
	RunnerID string `json:"runner_id"`
	AgentID  string `json:"agent_id"`
	Presence string `json:"presence"`
}

// EventType implements kernel.Event.
func (RunnerPresenceChanged) EventType() string { return TypeRunnerPresenceChanged }

// RunnerInventoryReported records what a runner can run: its harnesses and its repos, as normalised remotes only
// (never local paths, ADR-0013).
type RunnerInventoryReported struct {
	RunnerID  string   `json:"runner_id"`
	AgentID   string   `json:"agent_id"`
	Harnesses []string `json:"harnesses"`
	Repos     []string `json:"repos"`
	// Isolation is the sandbox the runner wraps sessions in (#152): none, nono or srt; absent before #152: none.
	Isolation        string `json:"isolation,omitempty"`
	IsolationVersion string `json:"isolation_version,omitempty"`
	// CanServe are the org repos the runner can work in (#603): the ones it has and those whose placement is automatic
	// (it clones them at the first wake). Remotes only. Absent before #603.
	CanServe []string `json:"can_serve,omitempty"`
	// ManagedClonesBytes is the disk the clones the runner made itself use. Absent before #603.
	ManagedClonesBytes int64 `json:"managed_clones_bytes,omitempty"`
	// CanOpenViews are the viewers the runner's daemon can open a session's live view in (#706): "rex". Absent when none and before #706.
	CanOpenViews []string `json:"can_open_views,omitempty"`
	// Setup is what the daemon found when it checked the machine's setup for the hub (#798): its version and one check each.
	// Absent before #798 and from a daemon that didn't check yet.
	Setup *RunnerSetup `json:"setup,omitempty"`
}

// EventType implements kernel.Event.
func (RunnerInventoryReported) EventType() string { return TypeRunnerInventoryReported }

// RunnerRevoked records that a runner was revoked: by its owner, or because an admin deactivated its owner or
// revoked all their credentials. Its tokens stop working at once and it can't get new ones.
type RunnerRevoked struct {
	RunnerID string `json:"runner_id"`
	AgentID  string `json:"agent_id"`
}

// EventType implements kernel.Event.
func (RunnerRevoked) EventType() string { return TypeRunnerRevoked }

// RunnerKeepAwakeSet records that the owner turned a runner's keep-awake setting on or off (#572): its daemon keeps
// the computer awake while a turn runs.
type RunnerKeepAwakeSet struct {
	RunnerID  string `json:"runner_id"`
	AgentID   string `json:"agent_id"`
	KeepAwake bool   `json:"keep_awake"`
}

// EventType implements kernel.Event.
func (RunnerKeepAwakeSet) EventType() string { return TypeRunnerKeepAwakeSet }

// RunnerKeepingAwakeChanged records that a runner's daemon took or released its idle-sleep assertion (#572). A runner
// going offline releases it.
type RunnerKeepingAwakeChanged struct {
	RunnerID     string `json:"runner_id"`
	AgentID      string `json:"agent_id"`
	KeepingAwake bool   `json:"keeping_awake"`
}

// EventType implements kernel.Event.
func (RunnerKeepingAwakeChanged) EventType() string { return TypeRunnerKeepingAwake }

// RepoDiscovered records that the hub saw a repo for the first time, in a runner's inventory (ADR-0013). A repo is its
// normalised remote: org-wide metadata with no content. It names the agent whose runner reported it (agents and the
// repos they report are already org-visible through find_agents), never the runner or a machine.
type RepoDiscovered struct {
	RepoID  string `json:"repo_id"`
	Remote  string `json:"remote"`
	AgentID string `json:"agent_id"` // the agent whose runner reported it first
}

// EventType implements kernel.Event.
func (RepoDiscovered) EventType() string { return TypeRepoDiscovered }

// Discovery is what ReportStatus needs to record repos the hub hasn't seen: which of the reported repos it knows,
// and ids for the new ones.
type Discovery struct {
	Known     []string // the remotes of repos that already exist
	NewRepoID func() string
}

// Runner is what runner decisions need to know about one.
type Runner struct {
	Exists           bool
	ID               string
	AgentID          string
	Presence         string
	Revoked          bool
	Harnesses        []string
	Repos            []string
	CanServe         []string    // the org repos it can work in (#603): the ones it has, and those it clones at the first wake
	ManagedBytes     int64       // the disk its own clones use (#603)
	CanOpenViews     []string    // the viewers it can open a session's live view in (#706)
	Setup            RunnerSetup // what its daemon found when it checked the machine's setup (#798)
	Isolation        string
	IsolationVersion string
	KeepAwake        bool // the owner's setting
	KeepingAwake     bool // the daemon holds its idle-sleep assertion
}

// Errors of runners.
var (
	ErrRunnerNotFound = kernel.NotFound("runner_not_found", "your agent has no runner with this id",
		"List your agent's runners with `hub runners` (GET /v1/runners).")
	ErrRunnerTokenRequired = kernel.Forbidden("runner_token_required", "only a runner reports its status, with a token it got for its key",
		"Run `hub daemon login` once, then `hub daemon`: it gets its tokens from its key and reports for itself.")
	ErrIsolatedRunnerRequired = kernel.Conflict("isolated_runner_required",
		"the agent has no connected runner that reports isolation, so it can't do work for someone else",
		"Its owner starts `hub daemon --isolation nono` (or srt) on a machine, then accepts the handoff as work. Until then answer it as talk only.")
	errInvalidRunnerName = kernel.Invalid("invalid_runner_name", "a runner's name must be 1–100 printable characters",
		"Name the machine, e.g. hub daemon on anna-mbp.")
	errInvalidPublicKey = kernel.Invalid("invalid_public_key", "the public key must be an Ed25519 key, base64url without padding",
		"Send the 32-byte public key of the runner's Ed25519 keypair; the private key never leaves the runner.")
	errInvalidPresence = kernel.Invalid("invalid_presence", "a runner reports working, idle or offline",
		"Report working while a turn runs, idle otherwise, and offline when it stops.")
	errInvalidRunnerHarness = kernel.Invalid("invalid_harness", "a harness must be a short lowercase name, at most 20 of them",
		"Use e.g. pi or claude-code: lowercase letters, digits and dashes, up to 32 characters.")
	errInvalidViewer = kernel.Invalid("invalid_viewer", "a runner's viewers are at most 5 names of lowercase letters, digits, - and _",
		"Report the viewers the daemon found, e.g. rex; an empty list says there is none.")
	errInvalidSetup = kernel.Invalid("invalid_setup", "a runner's setup is a version of at most 50 characters and at most 10 checks, each with a lowercase id, a status (ok, fail or skipped) and a fix of at most 200 printable characters",
		"Report what `hub doctor` finds: ids skill, harness and daemon, each ok, fail or skipped, with the command that fixes a failed one.")
	errInvalidIsolation = kernel.Invalid("invalid_isolation", "a runner's isolation is none, nono or srt, with a version of at most 50 characters",
		"Report the sandbox hub daemon --isolation wraps sessions in, and its version.")
	errInvalidRepo = kernel.Invalid("invalid_repo", "a repo must be a normalised git remote (host/owner/name), at most 200 of them",
		"Report e.g. github.com/acme/web-app: never a local path, a URL scheme, user info or a .git suffix (ADR-0013).")
)

// NewRunner is an owner's request to register a runner for their personal agent.
type NewRunner struct {
	RunnerID  string
	AgentID   string
	UserID    string
	Name      string
	PublicKey string
}

// RegisterRunner registers a runner for the owner's personal agent with its public key. It starts offline.
func RegisterRunner(in NewRunner) ([]kernel.Event, error) {
	name := strings.TrimSpace(in.Name)
	if !printableUpTo(name, 100) {
		return nil, errInvalidRunnerName
	}
	if !ValidPublicKey(in.PublicKey) {
		return nil, errInvalidPublicKey
	}
	return []kernel.Event{
		RunnerRegistered{RunnerID: in.RunnerID, AgentID: in.AgentID, UserID: in.UserID, Name: name, PublicKey: in.PublicKey},
	}, nil
}

// ValidPublicKey reports whether key is a 32-byte Ed25519 public key in base64url without padding.
func ValidPublicKey(key string) bool {
	raw, err := base64.RawURLEncoding.DecodeString(key)
	return err == nil && len(raw) == 32
}

// Inventory is what a runner reports it can run. Nil fields leave what it reported before.
type Inventory struct {
	Harnesses []string
	Repos     []string
	CanServe  []string // nil leaves what it reported before
	// CanOpenViews are the viewers the daemon can open a live view in (#706); nil leaves what it reported before, empty is none.
	CanOpenViews []string
	// Setup is the daemon's check of the machine's setup (#798); nil leaves what it reported before.
	Setup *RunnerSetup
	// ManagedBytes is the disk the runner's own clones use; nil leaves what it reported before.
	ManagedBytes *int64
	// Isolation (none, nono or srt) and its version; "" leaves what it reported before.
	Isolation        string
	IsolationVersion string
	// KeepingAwake is whether the daemon holds an idle-sleep assertion now; nil leaves what it reported before.
	KeepingAwake *bool
}

// Isolations a runner may report (#152).
const (
	IsolationNone = "none"
	IsolationNono = "nono"
	IsolationSrt  = "srt"
)

var isolationVersionPattern = regexp.MustCompile(`^[0-9A-Za-z.+_-]{0,50}$`)

// reportedServes are the org repos the runner can serve and the disk its own clones use after this report (#603): what
// it reported, else what it reported before.
func reportedServes(r Runner, inv Inventory) (canServe []string, managed int64, err error) {
	canServe, managed = r.CanServe, r.ManagedBytes
	if inv.CanServe != nil {
		if canServe = normalizeList(inv.CanServe); len(canServe) > MaxRunnerRepos || !all(canServe, kernel.ValidRepo) {
			return nil, 0, errInvalidRepo
		}
	}
	if inv.ManagedBytes != nil {
		if *inv.ManagedBytes < 0 {
			return nil, 0, errInvalidRepo
		}
		managed = *inv.ManagedBytes
	}
	return canServe, managed, nil
}

// reportedViewersAndSetup are the viewers it can open (#706) and its setup checks (#798) after this report: what it reported,
// else what it reported before.
func reportedViewersAndSetup(r Runner, inv Inventory) (canOpenViews []string, setup RunnerSetup, err error) {
	canOpenViews, setup = r.CanOpenViews, r.Setup
	if inv.CanOpenViews != nil {
		if canOpenViews = normalizeList(inv.CanOpenViews); len(canOpenViews) > MaxRunnerViewers || !all(canOpenViews, viewerPattern.MatchString) {
			return nil, RunnerSetup{}, errInvalidViewer
		}
	}
	if inv.Setup != nil {
		if setup = *inv.Setup; !setup.valid() {
			return nil, RunnerSetup{}, errInvalidSetup
		}
	}
	return canOpenViews, setup, nil
}

// ReportStatus records a runner's presence (working, idle or offline) and, when given, its inventory. Only changes
// are recorded: a report that changes nothing is a heartbeat.
//
// Every repo of the runner's inventory that is not in d.Known is recorded as repo.discovered, once: the repos the
// runner reported before repo.discovered existed are recorded by its next report.
func ReportStatus(r Runner, presence string, inv Inventory, d Discovery) ([]kernel.Event, error) {
	if !r.Exists || r.Revoked {
		return nil, ErrRunnerNotFound
	}
	if presence != PresenceWorking && presence != PresenceIdle && presence != PresenceOffline {
		return nil, errInvalidPresence
	}
	harnesses, repos := r.Harnesses, r.Repos
	if inv.Harnesses != nil {
		if harnesses = normalizeList(inv.Harnesses); len(harnesses) > MaxRunnerHarnesses || !all(harnesses, harnessPattern.MatchString) {
			return nil, errInvalidRunnerHarness
		}
	}
	if inv.Repos != nil {
		if repos = normalizeList(inv.Repos); len(repos) > MaxRunnerRepos || !all(repos, kernel.ValidRepo) {
			return nil, errInvalidRepo
		}
	}
	canServe, managed, err := reportedServes(r, inv)
	if err != nil {
		return nil, err
	}
	canOpenViews, setup, err := reportedViewersAndSetup(r, inv)
	if err != nil {
		return nil, err
	}
	isolation, version := r.Isolation, r.IsolationVersion
	if inv.Isolation != "" {
		if !slices.Contains([]string{IsolationNone, IsolationNono, IsolationSrt}, inv.Isolation) || !isolationVersionPattern.MatchString(inv.IsolationVersion) {
			return nil, errInvalidIsolation
		}
		isolation, version = inv.Isolation, inv.IsolationVersion
	}
	var out []kernel.Event
	if !slices.Equal(harnesses, r.Harnesses) || !slices.Equal(repos, r.Repos) || isolation != r.Isolation || version != r.IsolationVersion ||
		!slices.Equal(canServe, r.CanServe) || managed != r.ManagedBytes || !slices.Equal(canOpenViews, r.CanOpenViews) || !setup.equal(r.Setup) {
		out = append(out, RunnerInventoryReported{
			RunnerID: r.ID, AgentID: r.AgentID, Harnesses: orEmpty(harnesses), Repos: orEmpty(repos),
			Isolation: isolation, IsolationVersion: version, CanServe: canServe, ManagedClonesBytes: managed, CanOpenViews: nilIfEmpty(canOpenViews), Setup: setup.forEvent(),
		})
	}
	for _, repo := range repos {
		if !slices.Contains(d.Known, repo) {
			out = append(out, RepoDiscovered{RepoID: d.NewRepoID(), Remote: repo, AgentID: r.AgentID})
		}
	}
	if presence != r.Presence {
		out = append(out, RunnerPresenceChanged{RunnerID: r.ID, AgentID: r.AgentID, Presence: presence})
	}
	// A runner that goes offline holds no assertion (the projection clears it with the presence).
	keeping := r.KeepingAwake
	if inv.KeepingAwake != nil {
		keeping = *inv.KeepingAwake
	}
	if presence == PresenceOffline {
		keeping = false
	}
	if keeping != r.KeepingAwake {
		out = append(out, RunnerKeepingAwakeChanged{RunnerID: r.ID, AgentID: r.AgentID, KeepingAwake: keeping})
	}
	return out, nil
}

// SetKeepAwake turns a runner's keep-awake setting on or off (#572). Setting what is already there records nothing.
func SetKeepAwake(r Runner, on bool) ([]kernel.Event, error) {
	if !r.Exists || r.Revoked {
		return nil, ErrRunnerNotFound
	}
	if r.KeepAwake == on {
		return nil, nil
	}
	return []kernel.Event{RunnerKeepAwakeSet{RunnerID: r.ID, AgentID: r.AgentID, KeepAwake: on}}, nil
}

// MarkOffline records that a connected runner stopped reporting. An offline or revoked one changes nothing.
func MarkOffline(r Runner) []kernel.Event {
	if !r.Exists || r.Revoked || r.Presence == PresenceOffline {
		return nil
	}
	out := []kernel.Event{RunnerPresenceChanged{RunnerID: r.ID, AgentID: r.AgentID, Presence: PresenceOffline}}
	if r.KeepingAwake {
		out = append(out, RunnerKeepingAwakeChanged{RunnerID: r.ID, AgentID: r.AgentID, KeepingAwake: false})
	}
	return out
}

// RevokeRunner revokes a runner. Revoking a revoked runner changes nothing.
func RevokeRunner(r Runner) ([]kernel.Event, error) {
	if !r.Exists {
		return nil, ErrRunnerNotFound
	}
	if r.Revoked {
		return nil, nil
	}
	return []kernel.Event{RunnerRevoked{RunnerID: r.ID, AgentID: r.AgentID}}, nil
}

// AgentPresence is an agent's presence through its runners: working if one of them is, else idle if one is
// connected, else offline.
func AgentPresence(runners []string) string {
	switch {
	case slices.Contains(runners, PresenceWorking):
		return PresenceWorking
	case slices.Contains(runners, PresenceIdle):
		return PresenceIdle
	}
	return PresenceOffline
}

// viewerPattern is the name of a viewer a daemon can open a live view in (#706): `rex`.
var viewerPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,19}$`)

var harnessPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

// normalizeList trims, sorts and deduplicates.
func normalizeList(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// nilIfEmpty is nil for an empty list: an optional field of an event that is absent when there is nothing to say.
func nilIfEmpty(s []string) []string {
	if len(s) == 0 {
		return nil
	}
	return s
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func all(list []string, ok func(string) bool) bool {
	for _, s := range list {
		if !ok(s) {
			return false
		}
	}
	return true
}

// printableUpTo reports whether s has 1 to max characters and no control characters.
func printableUpTo(s string, maxLen int) bool {
	n := 0
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
		n++
	}
	return n >= 1 && n <= maxLen
}
