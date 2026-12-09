import { type ChangeEvent, type FormEvent, useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import {
	useLoadStatusRepository,
	useRequestStatusRepository,
} from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useSessionRepository } from "@/features/session";
import {
	useOrgReposRepository,
	useRepoDraftRepository,
	useRepoPeopleRepository,
	useRepoRemovalRepository,
	useRepoSuggestionsRepository,
	useSuggestionsStaleRepository,
} from "../repositories/use-repos.repository";
import { ReposServiceToken } from "../services/repos.service";
import { toRemovalDialog, toRepoRows, toSuggestionRows } from "../services/repos-settings.mapper";

/**
 * Settings → Hub → Repos (#617): the org's repos, what runners report that no admin added, and, for admins, Add and
 * Remove. Everyone reads the list; the hub says who is an admin (`me.user.role`) and refuses anyone else, so the page
 * only offers the buttons. The list and the suggestions change as `repo.added` and `repo.removed` arrive.
 */
export function useReposSettings() {
	const service = useInjected(ReposServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const isAdmin = useSessionRepository().me?.user.role === "admin";
	const repos = useOrgReposRepository();
	const suggestions = useRepoSuggestionsRepository();
	const stale = useSuggestionsStaleRepository();
	const people = useRepoPeopleRepository();
	const draft = useRepoDraftRepository(scope);
	const removal = useRepoRemovalRepository(scope);
	const load = useLoadStatusRepository(scope, "repos");
	const loadSuggestions = useLoadStatusRepository(scope, "suggestions");
	const add = useRequestStatusRepository(scope, "add");

	useEffect(() => {
		void scopes.track(scope, "repos", () => service.loadKnownRepos());
		void scopes.track(scope, "people", () => service.loadPeople());
		return () => void scopes.end(scope);
	}, [scopes, scope, service]);

	// Read again when the page opens and when a repo was removed (it may be a suggestion again): not on every change.
	// biome-ignore lint/correctness/useExhaustiveDependencies: `stale` is what asks for the second read
	useEffect(() => {
		void scopes.track(scope, "suggestions", () => service.loadSuggestions());
	}, [scopes, scope, service, stale]);

	const remote = draft.remote.trim();
	const dialog = toRemovalDialog(removal);
	const adding = add === "pending";

	const runAdd = (data: Record<string, string>) =>
		scopes.track(scope, "add", () => actions.request("repos.add", contextOf(data)));
	const dropRemoval = () => void actions.runById("repos.cancelRemove", contextOf({ scope }));

	return {
		viewModel: {
			status: repos ? ("ready" as const) : load,
			canManage: isAdmin,
			rows: repos ? toRepoRows(repos, people) : [],
			suggestionsStatus: suggestions ? ("ready" as const) : loadSuggestions,
			suggestions: suggestions ? toSuggestionRows(suggestions) : [],
			form: draft,
			canAdd: remote !== "" && !adding,
			adding,
			removalOpen: removal !== null,
			removalTitle: dialog.title,
			removalDescription: dialog.description,
		},
		handlers: {
			onRetry: () => void scopes.track(scope, "repos", () => service.loadKnownRepos()),
			onRetrySuggestions: () =>
				void scopes.track(scope, "suggestions", () => service.loadSuggestions()),
			onRemoteChange: (event: ChangeEvent<HTMLInputElement>) =>
				void service.changeDraft(scope, { remote: event.target.value }),
			onNameChange: (event: ChangeEvent<HTMLInputElement>) =>
				void service.changeDraft(scope, { name: event.target.value }),
			onBranchChange: (event: ChangeEvent<HTMLInputElement>) =>
				void service.changeDraft(scope, { defaultBranch: event.target.value }),
			onSubmit: (event: FormEvent<HTMLFormElement>) => {
				event.preventDefault();
				if (remote === "" || adding) {
					return;
				}
				void runAdd({
					remote,
					name: draft.name.trim(),
					defaultBranch: draft.defaultBranch.trim(),
				}).then((result) => {
					if (result.ok) {
						void service.changeDraft(scope, null);
					}
				});
			},
			onAddSuggestion: (suggestionRemote: string) => void runAdd({ remote: suggestionRemote }),
			onAskRemove: (data: Readonly<Record<string, string>>) =>
				void actions.runById("repos.askRemove", contextOf({ scope, ...data })),
			onCancelRemove: dropRemoval,
			onConfirmRemove: () => {
				if (!removal) {
					return;
				}
				dropRemoval();
				void actions.runById("repos.remove", contextOf({ repoId: removal.id }));
			},
		},
	};
}
