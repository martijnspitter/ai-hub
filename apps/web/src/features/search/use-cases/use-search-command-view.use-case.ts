import { useEffect, useId } from "react";
import type { CommandViewData, CommandViewInput } from "@/core/actions/command-view";
import { useInjected } from "@/core/di/use-injected";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useChannelsRepository, useThreadsRepository } from "@/features/channels";
import { useChatMeRepository, useConversationsRepository } from "@/features/direct-conversations";
import { useSearchResultsRepository } from "../repositories/use-search.repository";
import {
	maxRecentThreads,
	recentQuery,
	toRecentThreadItems,
	toSearchRequestQuery,
	toSearchViewData,
} from "../services/search.mapper";
import { pageHits, recentScope, SearchServiceToken } from "../services/search.service";

/**
 * The items of the command centre's search view (#403): what the hub finds for the typed query, narrowed by the "where"
 * dropdown, read after a pause in typing and cancelled by the next key. The command centre calls it while the view is on
 * top of its stack; leaving the view ends the scope and drops what was read.
 */
export function useSearchCommandView({ query, accessory }: CommandViewInput): CommandViewData {
	const service = useInjected(SearchServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const channels = useChannelsRepository();
	const results = useSearchResultsRepository(scope);
	const status = useRequestStatusRepository(scope, "search");
	const { conversations, self, actors } = useConversationsRepository();
	const me = useChatMeRepository();
	const threads = useThreadsRepository();
	const sent = toSearchRequestQuery(query, accessory);

	const idle = sent === "";
	const held = useSearchResultsRepository(recentScope);
	const recentFound = held?.query === recentQuery;

	useEffect(() => {
		if (idle) {
			return;
		}
		service.loadResultsSoon(scope, sent, pageHits);
		return () => service.loadResultsSoon(scope, "");
	}, [service, scope, sent, idle]);
	// The recents are read once and kept in the store under a scope of their own: the layout switch remounts this view,
	// and what was read stays until the last view that held the scope is gone.
	useEffect(() => {
		const release = service.changeScopeHold(recentScope);
		return () => {
			release();
			void scopes.end(scope);
		};
	}, [service, scopes, scope]);
	useEffect(() => {
		if (!idle || recentFound) {
			return;
		}
		service.loadResultsSoon(recentScope, recentQuery, maxRecentThreads);
		return () => service.loadResultsSoon(recentScope, "");
	}, [service, idle, recentFound]);

	const origin = window.location.origin;

	return toSearchViewData({
		results,
		status,
		query,
		where: accessory,
		channelNames: channels.map((channel) => channel.name),
		selfId: self?.id ?? null,
		origin,
		// Only the idle state lists them: nothing to compute once a query is typed.
		recents:
			sent === ""
				? toRecentThreadItems({
						channels,
						conversations,
						self,
						actors,
						me,
						threads,
						origin,
						found: recentFound && held ? held.hits : [],
					})
				: [],
	});
}
