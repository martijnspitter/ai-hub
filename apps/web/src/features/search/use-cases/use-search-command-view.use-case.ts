import { useEffect, useId } from "react";
import type { CommandViewData, CommandViewInput } from "@/core/actions/command-view";
import { useInjected } from "@/core/di/use-injected";
import { useRequestStatusRepository } from "@/core/repositories/use-request-status.repository";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useChannelsRepository, useThreadsRepository } from "@/features/channels";
import { useChatMeRepository, useConversationsRepository } from "@/features/chat";
import { useSearchResultsRepository } from "../repositories/use-search.repository";
import {
	maxRecentThreads,
	recentQuery,
	toRecentThreadItems,
	toSearchRequestQuery,
	toSearchViewData,
} from "../services/search.mapper";
import { pageHits, SearchServiceToken } from "../services/search.service";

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

	useEffect(() => {
		service.loadResultsSoon(
			scope,
			sent === "" ? recentQuery : sent,
			sent === "" ? maxRecentThreads : pageHits,
		);
		return () => service.loadResultsSoon(scope, "");
	}, [service, scope, sent]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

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
						found: results?.query === recentQuery ? results.hits : [],
					})
				: [],
	});
}
