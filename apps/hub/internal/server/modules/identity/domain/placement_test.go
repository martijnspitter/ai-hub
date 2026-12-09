package domain

import (
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

var placementRunner = Runner{Exists: true, ID: "run_1", AgentID: "agt_anna"}

func setPlacement(active bool, cur Placement, mode, folder string) func(Runner) ([]kernel.Event, error) {
	return func(r Runner) ([]kernel.Event, error) {
		return SetRepoPlacement(r, "repo_1", active, cur, mode, folder)
	}
}

func checkPlacement(active bool, cur Placement, check string) func(Runner) ([]kernel.Event, error) {
	return func(r Runner) ([]kernel.Event, error) { return CheckRepoPlacement(r, "repo_1", active, cur, check) }
}

func TestSetRepoPlacementToAFolder(t *testing.T) {
	kerneltest.Given(t, placementRunner, applyRunner).When(setPlacement(true, Placement{}, PlacementFolder, "/Users/anna/src/web-app")).
		Then(RunnerRepoPlacementSet{RunnerID: "run_1", AgentID: "agt_anna", RepoID: "repo_1", Mode: PlacementFolder, Folder: "/Users/anna/src/web-app"})
	kerneltest.Given(t, placementRunner, applyRunner).When(setPlacement(true, Placement{}, PlacementFolder, "~/src/web-app")).
		Then(RunnerRepoPlacementSet{RunnerID: "run_1", AgentID: "agt_anna", RepoID: "repo_1", Mode: PlacementFolder, Folder: "~/src/web-app"})
}

func TestSetRepoPlacementBackToAutomatic(t *testing.T) {
	cur := Placement{Mode: PlacementFolder, Folder: "/a", Check: CheckOK}
	kerneltest.Given(t, placementRunner, applyRunner).When(setPlacement(true, cur, PlacementAutomatic, "")).
		Then(RunnerRepoPlacementSet{RunnerID: "run_1", AgentID: "agt_anna", RepoID: "repo_1", Mode: PlacementAutomatic})
}

func TestSetRepoPlacementToWhatIsThereRecordsNothing(t *testing.T) {
	kerneltest.Given(t, placementRunner, applyRunner).When(setPlacement(true, Placement{}, PlacementAutomatic, "")).ThenNothing()
	cur := Placement{Mode: PlacementFolder, Folder: "/a"}
	kerneltest.Given(t, placementRunner, applyRunner).When(setPlacement(true, cur, PlacementFolder, "/a")).ThenNothing()
}

func TestSetRepoPlacementRefusals(t *testing.T) {
	g := func(r Runner) *kerneltest.Scenario[Runner] { return kerneltest.Given(t, r, applyRunner) }
	g(placementRunner).When(setPlacement(true, Placement{}, PlacementFolder, "")).ThenError("invalid_folder")
	g(placementRunner).When(setPlacement(true, Placement{}, PlacementFolder, "relative/path")).ThenError("invalid_folder")
	g(placementRunner).When(setPlacement(true, Placement{}, PlacementFolder, "/a\x1b[2J")).ThenError("invalid_folder")
	g(placementRunner).When(setPlacement(true, Placement{}, PlacementFolder, "/"+string(make([]byte, MaxFolderLength)))).ThenError("invalid_folder")
	g(placementRunner).When(setPlacement(true, Placement{}, PlacementAutomatic, "/a")).ThenError("invalid_placement_mode")
	g(placementRunner).When(setPlacement(true, Placement{}, "managed", "")).ThenError("invalid_placement_mode")
	g(placementRunner).When(setPlacement(false, Placement{}, PlacementAutomatic, "")).ThenError("repo_not_found")
	g(Runner{}).When(setPlacement(true, Placement{}, PlacementAutomatic, "")).ThenError("runner_not_found")
	g(Runner{Exists: true, ID: "run_1", Revoked: true}).When(setPlacement(true, Placement{}, PlacementAutomatic, "")).ThenError("runner_not_found")
}

func TestCheckRepoPlacement(t *testing.T) {
	folder := Placement{Mode: PlacementFolder, Folder: "/a"}
	for _, check := range []string{CheckOK, CheckNotFound, CheckNotARepo, CheckDifferentRemote, CheckSetByEnvironment} {
		kerneltest.Given(t, placementRunner, applyRunner).When(checkPlacement(true, folder, check)).
			Then(RunnerRepoPlacementChecked{RunnerID: "run_1", AgentID: "agt_anna", RepoID: "repo_1", Check: check})
	}
	kerneltest.Given(t, placementRunner, applyRunner).When(checkPlacement(true, Placement{Mode: PlacementFolder, Folder: "/a", Check: CheckOK}, CheckOK)).ThenNothing()
}

func TestCheckRepoPlacementOfAnAutomaticPlacementOnlyKnowsTheEnvironment(t *testing.T) {
	kerneltest.Given(t, placementRunner, applyRunner).When(checkPlacement(true, Placement{}, CheckSetByEnvironment)).
		Then(RunnerRepoPlacementChecked{RunnerID: "run_1", AgentID: "agt_anna", RepoID: "repo_1", Check: CheckSetByEnvironment})
	// the owner went back to automatic while the daemon was looking at the folder: a stale report
	kerneltest.Given(t, placementRunner, applyRunner).When(checkPlacement(true, Placement{}, CheckNotFound)).ThenNothing()
	kerneltest.Given(t, placementRunner, applyRunner).When(checkPlacement(false, Placement{Mode: PlacementFolder}, CheckOK)).ThenNothing()
}

func TestCheckRepoPlacementRefusals(t *testing.T) {
	kerneltest.Given(t, placementRunner, applyRunner).When(checkPlacement(true, Placement{}, "/Users/anna")).ThenError("invalid_placement_check")
	kerneltest.Given(t, Runner{}, applyRunner).When(checkPlacement(true, Placement{}, CheckOK)).ThenError("runner_not_found")
}
