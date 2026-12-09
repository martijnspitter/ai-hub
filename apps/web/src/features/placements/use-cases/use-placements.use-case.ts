import { type ChangeEvent, type FormEvent, useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import {
	useLoadStatusRepository,
	useRequestStatusRepository,
} from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { AgentServiceToken, useRunnersRepository } from "@/features/agent";
import { ReposServiceToken, useOrgReposRepository } from "@/features/repos";
import {
	usePlacementDraftsRepository,
	useRunnerPlacementsRepository,
} from "../repositories/use-placements.repository";
import { toRunnerSections } from "../services/placements.mapper";
import { PlacementsServiceToken } from "../services/placements.service";

/**
 * Settings → My agent → "Where your agent works" (#618): for each of your runners and each org repo, Automatic (a
 * clone the daemon keeps) or a folder you typed, with what the daemon found there, live from the owner's
 * `runner.repo_placement_*` events. Saving runs `settings.runner.placement`; the hub decides who may (only you) and
 * never sends the folder to anyone else.
 */
export function usePlacements() {
	const placements = useInjected(PlacementsServiceToken);
	const agent = useInjected(AgentServiceToken);
	const repoService = useInjected(ReposServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const runners = useRunnersRepository();
	const repos = useOrgReposRepository();
	const byRunner = useRunnerPlacementsRepository();
	const drafts = usePlacementDraftsRepository(scope);
	const runnersLoad = useLoadStatusRepository(scope, "runners");
	const reposLoad = useLoadStatusRepository(scope, "repos");
	const placementsLoad = useLoadStatusRepository(scope, "placements");
	const saving = useRequestStatusRepository(scope, "save") === "pending";
	const runnerIds = Object.keys(runners ?? {})
		.toSorted()
		.join(",");

	const loadRunners = () => void scopes.track(scope, "runners", () => agent.loadRunners());
	const loadRepos = () => void scopes.track(scope, "repos", () => repoService.loadKnownRepos());
	const loadPlacements = () =>
		void scopes.track(scope, "placements", () =>
			placements.loadPlacements(runnerIds === "" ? [] : runnerIds.split(",")),
		);

	useEffect(() => {
		void scopes.track(scope, "runners", () => agent.loadRunners());
		void scopes.track(scope, "repos", () => repoService.loadKnownRepos());
		return () => void scopes.end(scope);
	}, [scopes, scope, agent, repoService]);

	// A runner that registers while the page is open has its repos read too.
	useEffect(() => {
		if (runnerIds !== "") {
			void scopes.track(scope, "placements", () => placements.loadPlacements(runnerIds.split(",")));
		}
	}, [scopes, scope, placements, runnerIds]);

	const status = !runners ? runnersLoad : !repos ? reposLoad : ("ready" as const);
	const sections =
		runners && repos
			? toRunnerSections(
					Object.values(runners),
					repos,
					byRunner,
					drafts,
					placementsLoad === "failed",
				)
			: [];

	return {
		viewModel: {
			status,
			empty: status === "ready" && sections.length === 0 ? ("runners" as const) : null,
			noRepos: status === "ready" && sections.length > 0 && repos?.length === 0,
			sections,
			saving,
		},
		handlers: {
			onRetry: () => {
				loadRunners();
				loadRepos();
				loadPlacements();
			},
			// Automatic is saved at once when a folder was saved; with nothing saved it only drops the unsaved folder.
			onChooseAutomatic: (runnerId: string, repoId: string, key: string, savedFolder: boolean) =>
				void (savedFolder
					? actions.runById(
							"settings.runner.placement",
							contextOf({ runnerId, repoId, mode: "automatic" }),
						)
					: placements.changeDraft(scope, key, null)),
			onChooseFolder: (key: string, folder: string) =>
				void placements.changeDraft(scope, key, { mode: "folder", folder }),
			onFolderChange: (key: string, event: ChangeEvent<HTMLInputElement>) =>
				void placements.changeDraft(scope, key, { mode: "folder", folder: event.target.value }),
			onSave: (data: Readonly<Record<string, string>>, event?: FormEvent) => {
				event?.preventDefault();
				void scopes.track(scope, "save", () =>
					actions.request("settings.runner.placement", contextOf({ ...data })),
				);
			},
		},
	};
}
