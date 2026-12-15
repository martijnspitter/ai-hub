package domain

import (
	"cmp"
	"strconv"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Offered extensions and switches (ADR-0038 amendment 1, point 3; #738). Besides the default set (hub.go), an admin offers prompt
// extensions to the whole org: the hub holds their prompts (in extension.offered), every member sees their commands next to the
// default set's, and their invoker's own agent runs them as it runs the hub's. An admin withdraws an offered extension, and turns
// any of the hub's commands off and on again, the default set's included. Every change is an event, so it is in the log.

// Event types.
const (
	TypeExtensionOffered   = "extension.offered"
	TypeExtensionWithdrawn = "extension.withdrawn"
	TypeCommandTurnedOff   = "command.turned_off"
	TypeCommandTurnedOn    = "command.turned_on"
)

// MaxOfferedExtensions bounds the extensions a hub offers (the default set not counted).
const MaxOfferedExtensions = 20

// Why an invocation of a hub command ends at start when the hub's extensions changed since it was run.
const (
	ReasonOfferedVersionChanged = "an admin offered another version of this command since it was run: run it again"
	ReasonExtensionWithdrawn    = "an admin withdrew this command's extension since it was run"
	ReasonCommandTurnedOff      = "an admin turned this command off since it was run"
)

// OfferedCommand is a command of an offered extension, with its prompt: the hub holds it.
type OfferedCommand struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Effects     string `json:"effects"`
	Args        []Arg  `json:"args,omitempty"`
	Prompt      string `json:"prompt"`
	// Output is what its answer must hold ([commands.output]); optional, so version 1 stays.
	Output *Output `json:"output,omitempty"`
}

// Command is the declared command, without its prompt.
func (c OfferedCommand) Command() Command {
	return Command{ID: c.ID, Kind: c.Kind, Title: c.Title, Description: c.Description, Effects: c.Effects, Args: c.Args, Output: c.Output}
}

// ExtensionOffered records an admin offering an extension to the org, with its prompts: it replaces the version offered under
// that id before. The event's actor is the admin.
type ExtensionOffered struct {
	ExtensionID   string           `json:"extension_id"`
	Name          string           `json:"name"`
	Version       string           `json:"version"`
	MinHubVersion string           `json:"min_hub_version,omitempty"`
	Commands      []OfferedCommand `json:"commands,omitempty"`
}

// EventType implements kernel.Event.
func (ExtensionOffered) EventType() string { return TypeExtensionOffered }

// ExtensionWithdrawn records an admin taking an offered extension off the hub.
type ExtensionWithdrawn struct {
	ExtensionID string `json:"extension_id"`
	Version     string `json:"version"`
}

// EventType implements kernel.Event.
func (ExtensionWithdrawn) EventType() string { return TypeExtensionWithdrawn }

// CommandTurnedOff records an admin turning one of the hub's commands off for everyone.
type CommandTurnedOff struct {
	ExtensionID string `json:"extension_id"`
	CommandID   string `json:"command_id"`
}

// EventType implements kernel.Event.
func (CommandTurnedOff) EventType() string { return TypeCommandTurnedOff }

// CommandTurnedOn records an admin turning one of the hub's commands on again.
type CommandTurnedOn struct {
	ExtensionID string `json:"extension_id"`
	CommandID   string `json:"command_id"`
}

// EventType implements kernel.Event.
func (CommandTurnedOn) EventType() string { return TypeCommandTurnedOn }

// Errors.
var (
	ErrVersionNotNewer = kernel.Conflict("extension_version_not_newer", "the hub offered this extension in this version or a newer one before",
		"Bump version in hub-extension.toml (it must be newer than any offered under this id, also one since withdrawn) and offer it again.")
	ErrTooManyHubExtensions = kernel.Conflict("too_many_hub_extensions", "the hub offers 20 extensions already",
		"Withdraw one nobody uses (hub extension withdraw <id>) before offering another.")
	ErrHubExtensionNotFound = kernel.NotFound("hub_extension_not_found", "the hub offers no extension with this id",
		"List the hub's extensions with hub extension list --hub.")
	ErrDefaultExtension = kernel.Conflict("default_extension", "the default set (hub) ships with the hub and can't be withdrawn",
		"Turn the commands you don't want off instead: hub command off hub/<id>.")
	ErrCommandTurnedOff = kernel.Conflict("command_turned_off", "an admin turned this command off",
		"Ask an admin of this hub to turn it on again (hub command on <extension>/<id>), or pick another command (hub command list).")
)

// OfferState is what the hub holds of an id an admin offers: how many extensions it offers now, the version offered under the
// id now ("" when none) and the highest version ever offered under it ("" when never; kept after a withdrawal).
type OfferState struct {
	Offered int
	Current string
	Highest string
}

// Offer decides offering an extension to the org: the rules of a hub extension (extmanifest, prompt commands only, a prompt per
// command within MaxHubPromptBytes), read commands only, not the default set's id, a version strictly newer than any offered under
// the id, and at most MaxOfferedExtensions. Offering an id the hub offers replaces it. The secret guard is the platform's: it
// sees the prompts in the event.
func Offer(m extmanifest.Manifest, prompts map[string]string, s OfferState) ([]kernel.Event, error) {
	if m.ID == HubExtensionID {
		return nil, invalidOffer(`the id "hub" is the default set that ships with the hub`)
	}
	h, err := checkHubExtension(m, prompts)
	if err != nil {
		return nil, invalidOffer(err.Error())
	}
	for _, c := range h.Commands {
		if c.Effects != extmanifest.EffectsRead {
			return nil, invalidOffer("command " + c.ID + `: an offered command only reads (effects = "read"): it runs for every member's agent`)
		}
	}
	if s.Highest != "" && !NewerVersion(m.Version, s.Highest) {
		return nil, ErrVersionNotNewer
	}
	if s.Current == "" && s.Offered >= MaxOfferedExtensions {
		return nil, ErrTooManyHubExtensions
	}
	ev := ExtensionOffered{ExtensionID: h.ID, Name: h.Name, Version: h.Version, MinHubVersion: m.MinHubVersion}
	for _, c := range h.Commands {
		ev.Commands = append(ev.Commands, OfferedCommand{
			ID: c.ID, Kind: c.Kind, Title: c.Title, Description: c.Description, Effects: c.Effects, Args: c.Args, Prompt: h.Prompts[c.ID],
			Output: c.Output,
		})
	}
	return []kernel.Event{ev}, nil
}

func invalidOffer(msg string) error {
	return kernel.Invalid("invalid_manifest", msg, "Fix hub-extension.toml or the prompt files and offer the folder again.")
}

// Withdraw decides taking an offered extension off the hub; current is the version it offers under the id ("" when none). The
// default set can't be withdrawn, only its commands turned off.
func Withdraw(extensionID, current string) ([]kernel.Event, error) {
	if extensionID == HubExtensionID {
		return nil, ErrDefaultExtension
	}
	if current == "" {
		return nil, ErrHubExtensionNotFound
	}
	return []kernel.Event{ExtensionWithdrawn{ExtensionID: extensionID, Version: current}}, nil
}

// SetEnabled decides turning one of the hub's commands off or on (cmd is nil when the hub's extension has none by that id); off is
// its switch now. Setting the state it has changes nothing.
func SetEnabled(extensionID string, cmd *Command, off, enabled bool) ([]kernel.Event, error) {
	if cmd == nil {
		return nil, ErrCommandNotFound
	}
	switch {
	case enabled == !off:
		return nil, nil
	case enabled:
		return []kernel.Event{CommandTurnedOn{ExtensionID: extensionID, CommandID: cmd.ID}}, nil
	default:
		return []kernel.Event{CommandTurnedOff{ExtensionID: extensionID, CommandID: cmd.ID}}, nil
	}
}

// HubNow is what the hub holds now of the hub command an invocation recorded: its extension's version ("" once withdrawn) and
// whether an admin turned the command off.
type HubNow struct {
	Version string
	Off     bool
}

// hubEnd is why a hub command's invocation can't run its prompt now, "" when it can.
func hubEnd(inv Invocation, now HubNow) string {
	switch {
	case now.Version == "":
		return ReasonExtensionWithdrawn
	case now.Version != inv.ExtensionVersion && inv.ExtensionID == HubExtensionID:
		return ReasonHubVersionChanged
	case now.Version != inv.ExtensionVersion:
		return ReasonOfferedVersionChanged
	case now.Off:
		return ReasonCommandTurnedOff
	}
	return ""
}

// NewerVersion reports whether semantic version a is newer than b (a leading v allowed; a pre-release is older than its release).
// A version that doesn't parse is never newer.
func NewerVersion(a, b string) bool {
	x, okA := parseVersion(a)
	y, okB := parseVersion(b)
	if !okA || !okB {
		return false
	}
	for i := range x.core {
		if x.core[i] != y.core[i] {
			return x.core[i] > y.core[i]
		}
	}
	return comparePre(x.pre, y.pre) > 0
}

type version struct {
	core [3]int
	pre  []string
}

func parseVersion(v string) (version, bool) {
	var out version
	v = strings.TrimPrefix(v, "v")
	v, pre, hasPre := strings.Cut(v, "-")
	if hasPre {
		if pre == "" {
			return out, false
		}
		out.pre = strings.Split(pre, ".")
	}
	parts := strings.Split(v, ".")
	if len(parts) != len(out.core) {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out.core[i] = n
	}
	return out, true
}

// comparePre orders pre-release identifiers by semver's precedence: none is the newest; numeric ones compare as numbers and are
// older than alphanumeric ones; a longer list is newer when the shorter one is its prefix.
func comparePre(a, b []string) int {
	switch {
	case len(a) == 0 && len(b) == 0:
		return 0
	case len(a) == 0:
		return 1
	case len(b) == 0:
		return -1
	}
	for i := 0; i < len(a) && i < len(b); i++ {
		if c := compareIdent(a[i], b[i]); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(a), len(b))
}

func compareIdent(a, b string) int {
	na, errA := strconv.Atoi(a)
	nb, errB := strconv.Atoi(b)
	switch {
	case errA == nil && errB == nil:
		return cmp.Compare(na, nb)
	case errA == nil:
		return -1
	case errB == nil:
		return 1
	}
	return strings.Compare(a, b)
}
