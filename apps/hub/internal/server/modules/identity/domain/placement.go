package domain

import (
	"strings"
	"unicode"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Placements (#603, ADR-0013 amendment 2): where a runner works in each of the org's repos. `automatic` (the default)
// is what the daemon does without being told; `folder` is a folder on the runner's machine its owner chose.
//
// The folder is a local path, and the one the hub keeps: readable only by the runner's owner and that runner's daemon,
// never in an inventory, never in another person's view or in a log. It is redacted from the log when the owner clears
// it or replaces it, and when the runner is revoked (the app asks for the redactions; see FolderRedaction).

// Placement event types.
const (
	TypeRunnerRepoPlacementSet     = "runner.repo_placement_set"
	TypeRunnerRepoPlacementChecked = "runner.repo_placement_checked"
)

// Placement modes.
const (
	PlacementAutomatic = "automatic"
	PlacementFolder    = "folder"
)

// Checks: what the daemon found at a folder, or that its environment names the repo.
const (
	CheckOK               = "ok"
	CheckNotFound         = "not_found"
	CheckNotARepo         = "not_a_repo"
	CheckDifferentRemote  = "different_remote"
	CheckSetByEnvironment = "set_by_environment"
)

// MaxFolderLength is the longest folder a placement may name.
const MaxFolderLength = 4096

// RunnerRepoPlacementSet records that the owner chose where a runner works in a repo. Folder is empty with
// `automatic`, and once redacted.
type RunnerRepoPlacementSet struct {
	RunnerID string `json:"runner_id"`
	AgentID  string `json:"agent_id"`
	RepoID   string `json:"repo_id"`
	Mode     string `json:"mode"`
	Folder   string `json:"folder"`
}

// EventType implements kernel.Event.
func (RunnerRepoPlacementSet) EventType() string { return TypeRunnerRepoPlacementSet }

// RunnerRepoPlacementChecked records what a runner's daemon found at the folder it was given for a repo: never the path.
type RunnerRepoPlacementChecked struct {
	RunnerID string `json:"runner_id"`
	AgentID  string `json:"agent_id"`
	RepoID   string `json:"repo_id"`
	Check    string `json:"check"`
}

// EventType implements kernel.Event.
func (RunnerRepoPlacementChecked) EventType() string { return TypeRunnerRepoPlacementChecked }

// Placement is a runner's placement for one repo as it stands. The zero value is `automatic`, never checked.
type Placement struct {
	Mode   string // "" is automatic
	Folder string
	Check  string // the daemon's last report; "" until it reports
}

// Errors of placements.
var (
	errInvalidFolder = kernel.Invalid("invalid_folder", "a folder must be an absolute path (/… or ~/…) of at most 4096 printable characters",
		"Give the folder on the runner's machine, e.g. /Users/anna/src/acme/web-app or ~/src/acme/web-app.")
	errInvalidPlacementMode = kernel.Invalid("invalid_placement_mode", "a placement is automatic, or folder with the folder's path",
		"Use mode automatic without a folder, or mode folder with the folder.")
	errInvalidCheck = kernel.Invalid("invalid_placement_check", "a check is ok, not_found, not_a_repo, different_remote or set_by_environment",
		"Report what you found at the folder, never its path.")
)

// ValidFolder reports whether folder is a path a placement may name: absolute (or under home), printable, bounded.
func ValidFolder(folder string) bool {
	if len(folder) == 0 || len(folder) > MaxFolderLength {
		return false
	}
	for _, r := range folder {
		if unicode.IsControl(r) {
			return false
		}
	}
	return strings.HasPrefix(folder, "/") || folder == "~" || strings.HasPrefix(folder, "~/")
}

func (p Placement) mode() string {
	if p.Mode == "" {
		return PlacementAutomatic
	}
	return p.Mode
}

// SetRepoPlacement sets where the runner works in a repo of the org's list. repoActive is whether the repo is on the
// list now (else repo_not_found). Setting what is already there records nothing. A new folder resets the check until
// the daemon reports on it.
func SetRepoPlacement(r Runner, repoID string, repoActive bool, cur Placement, mode, folder string) ([]kernel.Event, error) {
	if !r.Exists || r.Revoked {
		return nil, ErrRunnerNotFound
	}
	if !repoActive {
		return nil, ErrRepoNotInOrg
	}
	switch mode {
	case PlacementAutomatic:
		if folder != "" {
			return nil, errInvalidPlacementMode
		}
	case PlacementFolder:
		if !ValidFolder(folder) {
			return nil, errInvalidFolder
		}
	default:
		return nil, errInvalidPlacementMode
	}
	if cur.mode() == mode && cur.Folder == folder {
		return nil, nil
	}
	return []kernel.Event{RunnerRepoPlacementSet{RunnerID: r.ID, AgentID: r.AgentID, RepoID: repoID, Mode: mode, Folder: folder}}, nil
}

// CheckRepoPlacement records what the runner's daemon found for a repo. A report that says what the hub has, for a
// repo that left the list, or `ok`, `not_found`, `not_a_repo` or `different_remote` for a placement that isn't a
// folder (the owner changed it meanwhile) changes nothing.
func CheckRepoPlacement(r Runner, repoID string, repoActive bool, cur Placement, check string) ([]kernel.Event, error) {
	if !r.Exists || r.Revoked {
		return nil, ErrRunnerNotFound
	}
	switch check {
	case CheckOK, CheckNotFound, CheckNotARepo, CheckDifferentRemote, CheckSetByEnvironment:
	default:
		return nil, errInvalidCheck
	}
	if !repoActive || cur.Check == check || (cur.mode() != PlacementFolder && check != CheckSetByEnvironment) {
		return nil, nil
	}
	return []kernel.Event{RunnerRepoPlacementChecked{RunnerID: r.ID, AgentID: r.AgentID, RepoID: repoID, Check: check}}, nil
}
