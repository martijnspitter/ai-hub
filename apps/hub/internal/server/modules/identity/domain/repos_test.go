package domain

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

func applyRepo(r OrgRepo, e kernel.Event) OrgRepo {
	switch ev := e.(type) {
	case RepoAdded:
		r.ID, r.Active = ev.RepoID, true
	case RepoRemoved:
		r.Active = false
	}
	return r
}

func addRepo(in NewOrgRepo) func(OrgRepo) ([]kernel.Event, error) {
	return func(r OrgRepo) ([]kernel.Event, error) { return AddRepo(r, in) }
}

var web = NewOrgRepo{RepoID: "repo_1", Remote: "git@GitHub.com:acme/web-app.git", Name: " Web app ", DefaultBranch: "develop", AdminID: "usr_anna"}

var webAdded = RepoAdded{RepoID: "repo_1", Remote: "github.com/acme/web-app", Name: "Web app", DefaultBranch: "develop", AddedBy: "usr_anna"}

func TestAddRepoNormalisesTheRemote(t *testing.T) {
	kerneltest.Given(t, OrgRepo{}, applyRepo).When(addRepo(web)).Then(webAdded)
}

func TestAddRepoDefaultsTheNameAndTheBranch(t *testing.T) {
	in := NewOrgRepo{RepoID: "repo_1", Remote: "https://github.com/acme/web-app", AdminID: "usr_anna"}
	kerneltest.Given(t, OrgRepo{}, applyRepo).When(addRepo(in)).
		Then(RepoAdded{RepoID: "repo_1", Remote: "github.com/acme/web-app", Name: "web-app", DefaultBranch: "main", AddedBy: "usr_anna"})
}

func TestAddRepoTwiceIsConflict(t *testing.T) {
	kerneltest.Given(t, OrgRepo{}, applyRepo, webAdded).When(addRepo(web)).ThenError(ErrRepoAlreadyAdded.Code)
}

func TestAddRepoAgainAfterRemovalKeepsItsId(t *testing.T) {
	removed := RepoRemoved{RepoID: "repo_1", Remote: "github.com/acme/web-app", RemovedBy: "usr_anna"}
	in := web
	in.RepoID = "repo_other"
	kerneltest.Given(t, OrgRepo{}, applyRepo, webAdded, removed).When(addRepo(in)).Then(webAdded)
}

func TestAddRepoReusesTheIdOfASuggestion(t *testing.T) {
	kerneltest.Given(t, OrgRepo{ID: "repo_seen"}, applyRepo).When(addRepo(web)).
		Then(RepoAdded{RepoID: "repo_seen", Remote: "github.com/acme/web-app", Name: "Web app", DefaultBranch: "develop", AddedBy: "usr_anna"})
}

func TestAddRepoRefusesWhatIsNotARemote(t *testing.T) {
	for _, remote := range []string{"", "/home/anna/web-app", "file:///srv/git/web-app", "web-app", "github.com", "github.com/acme/../x"} {
		in := web
		in.Remote = remote
		kerneltest.Given(t, OrgRepo{}, applyRepo).When(addRepo(in)).ThenError(errInvalidOrgRepo.Code)
	}
	in := web
	in.Name = "bad\nname"
	kerneltest.Given(t, OrgRepo{}, applyRepo).When(addRepo(in)).ThenError(errInvalidRepoName.Code)
	in = web
	in.DefaultBranch = "main branch"
	kerneltest.Given(t, OrgRepo{}, applyRepo).When(addRepo(in)).ThenError(errInvalidBranch.Code)
}

func TestRemoveRepo(t *testing.T) {
	remove := func(r OrgRepo) ([]kernel.Event, error) { return RemoveRepo(r, "github.com/acme/web-app", "usr_anna") }
	removed := RepoRemoved{RepoID: "repo_1", Remote: "github.com/acme/web-app", RemovedBy: "usr_anna"}
	kerneltest.Given(t, OrgRepo{}, applyRepo, webAdded).When(remove).Then(removed)
	kerneltest.Given(t, OrgRepo{}, applyRepo, webAdded, removed).When(remove).ThenError(ErrRepoNotInOrg.Code)
	kerneltest.Given(t, OrgRepo{}, applyRepo).When(remove).ThenError(ErrRepoNotInOrg.Code)
	// A suggestion (the hub saw it in an inventory) isn't on the list.
	kerneltest.Given(t, OrgRepo{ID: "repo_seen"}, applyRepo).When(remove).ThenError(ErrRepoNotInOrg.Code)
}
