package domain

import (
	"regexp"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Org repos (#603, ADR-0013): the organisation curates the list of repos its agents work in. An admin adds a repo by
// its remote with a display name and a default branch, and removes it again; what runners report is only a
// suggestion until then. A repo is its normalised remote, never a local path.

// Org repo event types.
const (
	TypeRepoAdded   = "repo.added"
	TypeRepoRemoved = "repo.removed"
)

// RepoAdded records that an admin put a repo on the org's list. Adding a repo that was removed brings it back with
// the same id.
type RepoAdded struct {
	RepoID        string `json:"repo_id"`
	Remote        string `json:"remote"` // normalised: github.com/acme/web-app
	Name          string `json:"name"`
	DefaultBranch string `json:"default_branch"`
	AddedBy       string `json:"added_by"` // the admin's user id
}

// EventType implements kernel.Event.
func (RepoAdded) EventType() string { return TypeRepoAdded }

// RepoRemoved records that an admin took a repo off the org's list. Channels and threads that point at it keep it.
type RepoRemoved struct {
	RepoID    string `json:"repo_id"`
	Remote    string `json:"remote"`
	RemovedBy string `json:"removed_by"` // the admin's user id
}

// EventType implements kernel.Event.
func (RepoRemoved) EventType() string { return TypeRepoRemoved }

// OrgRepo is what org repo decisions need to know about a repo's remote.
type OrgRepo struct {
	ID     string // the id of the repo with this remote, "" when the hub has none yet
	Active bool   // on the org's list now
}

// NewOrgRepo is an admin's request to add a repo.
type NewOrgRepo struct {
	RepoID        string // for a remote the hub has no repo for yet
	Remote        string // in any form NormalizeRemote reads
	Name          string // "" = the last segment of the remote
	DefaultBranch string // "" = main
	AdminID       string
}

// DefaultBranchName is the default branch of a repo added without one.
const DefaultBranchName = "main"

// Errors of org repos.
var (
	ErrRepoAlreadyAdded = kernel.Conflict("repo_already_added", "this repo is already on the org's list",
		"List the org's repos with `hub repos`; to change one, remove it and add it again.")
	ErrRepoNotInOrg = kernel.NotFound("repo_not_found", "this repo is not on the org's list",
		"List the org's repos with `hub repos` (GET /v1/repos); give its remote, e.g. github.com/acme/web-app.")
	errInvalidOrgRepo = kernel.Invalid("invalid_repo", "a repo must be a git remote: host/owner/name, or an SSH or HTTPS URL, never a local path",
		"Give e.g. github.com/acme/web-app or git@github.com:acme/web-app.git.")
	errInvalidRepoName = kernel.Invalid("invalid_repo_name", "a repo's name must be 1–100 printable characters",
		"Name it as people say it, e.g. Web app.")
	errInvalidBranch = kernel.Invalid("invalid_default_branch", "a default branch is 1–100 letters, digits, dots, dashes, underscores and slashes",
		"Give e.g. main or release/1.2.")
)

var branchPattern = regexp.MustCompile(`^[A-Za-z0-9._/-]{1,100}$`)

// NormalizeOrgRepo is the normalised remote of a repo as an admin typed it, or invalid_repo.
func NormalizeOrgRepo(remote string) (string, error) {
	if remote = strings.TrimSpace(remote); kernel.ValidRepo(remote) {
		return remote, nil // already the hub's form
	}
	repo, ok := kernel.NormalizeRemote(remote)
	if !ok || !kernel.ValidRepo(repo) {
		return "", errInvalidOrgRepo
	}
	return repo, nil
}

// AddRepo puts a repo on the org's list.
func AddRepo(r OrgRepo, in NewOrgRepo) ([]kernel.Event, error) {
	remote, err := NormalizeOrgRepo(in.Remote)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = remote[strings.LastIndex(remote, "/")+1:]
	}
	if !printableUpTo(name, 100) {
		return nil, errInvalidRepoName
	}
	branch := strings.TrimSpace(in.DefaultBranch)
	if branch == "" {
		branch = DefaultBranchName
	}
	if !branchPattern.MatchString(branch) {
		return nil, errInvalidBranch
	}
	if r.Active {
		return nil, ErrRepoAlreadyAdded
	}
	id := in.RepoID
	if r.ID != "" {
		id = r.ID
	}
	return []kernel.Event{RepoAdded{RepoID: id, Remote: remote, Name: name, DefaultBranch: branch, AddedBy: in.AdminID}}, nil
}

// RemoveRepo takes a repo off the org's list. A repo that isn't on it is repo_not_found.
func RemoveRepo(r OrgRepo, remote, adminID string) ([]kernel.Event, error) {
	if !r.Active {
		return nil, ErrRepoNotInOrg
	}
	return []kernel.Event{RepoRemoved{RepoID: r.ID, Remote: remote, RemovedBy: adminID}}, nil
}
