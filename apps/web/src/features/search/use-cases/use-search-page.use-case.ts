import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useListSelection } from "@/core/actions/use-list-selection";
import { useInjected } from "@/core/di/use-injected";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useConversationsRepository } from "@/features/chat";
import { paths } from "@/shared/lib/paths";
import {
	useSearchDraftRepository,
	useSearchResultsRepository,
} from "../repositories/use-search.repository";
import {
	cleanQuery,
	toChipViewModels,
	toSearchHitViewModel,
	toSearchState,
} from "../services/search.mapper";
import { SearchServiceToken } from "../services/search.service";

/**
 * The search page (`/search?q=`): what the hub finds for the query in the URL, as threads with the best matching
 * message. The query's operators show as chips that take themselves out. Submitting only changes the URL (the
 * `search.results` action); the page reads again whenever the query does.
 */
export function useSearchPage(query: string) {
	const service = useInjected(SearchServiceToken);
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const results = useSearchResultsRepository(scope);
	const draft = useSearchDraftRepository(scope);
	const load = useRequestStatusRepository(scope, "search");
	const more = useRequestStatusRepository(scope, "more");
	const { self } = useConversationsRepository();
	const selfId = self?.id ?? null;
	const asked = cleanQuery(query);

	useEffect(() => {
		if (asked !== "") {
			void service.loadResults(scope, asked);
		}
	}, [service, scope, asked]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	const state = asked === "" ? ("idle" as const) : toSearchState(results, load, asked);
	const hits =
		results?.query === asked ? results.hits.map((hit) => toSearchHitViewModel(hit, selfId)) : [];
	const selection = useListSelection(
		scope,
		hits.map((hit) => ({ id: hit.id, openPath: hit.path })),
	);
	const text = draft?.base === query ? draft.text : query;
	const submit = (value: string) =>
		void actions.runById(
			"search.results",
			contextOf({
				path: cleanQuery(value) === "" ? paths.search : paths.searchFor(cleanQuery(value)),
			}),
		);

	return {
		viewModel: {
			text,
			query: asked,
			state,
			hits,
			selectedId: selection.selectedId,
			chips: toChipViewModels(query),
			hasMore: state === "ready" && results?.nextCursor != null,
			loadingMore: more === "pending",
		},
		handlers: {
			...selection.handlers,
			onTextChange: (value: string) => void service.changeDraft(scope, query, value),
			onSubmit: () => submit(text),
			onRemoveChip: (withoutQuery: string) => submit(withoutQuery),
			onRetry: () => void service.loadResults(scope, asked),
			onLoadMore: () => {
				if (results?.nextCursor) {
					void service.loadResults(scope, asked, results.nextCursor);
				}
			},
		},
	};
}
