import { formatDateTime } from "@/core/i18n/format";
import { translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import { parseSearchQuery, removeSearchChip, type SearchChip } from "@/shared/lib/search-query";
import { parseSnippet, snippetText } from "@/shared/lib/search-snippet";
import type {
	SearchChipViewModel,
	SearchHit,
	SearchHitViewModel,
	SearchPreview,
	SearchResults,
} from "../types/search.types";

/** The query as a person typed it, trimmed: what is sent, and what an empty search is. */
export const cleanQuery = (query: string) => query.trim();

/** The thread a hit is in, opened at its matching message. A swarm channel is read-only and has no message to open. */
export function hitPath(hit: SearchHit, selfId: string | null): string {
	const { space, threadId, messageId } = hit;
	switch (space.kind) {
		case "channel":
			return space.name
				? paths.atMessage(paths.channelThread(space.name, threadId), messageId)
				: paths.channels;
		case "direct":
			return paths.atMessage(
				space.id === selfId
					? paths.meThread(threadId)
					: paths.conversationThread(space.id, threadId),
				messageId,
			);
		default:
			return space.kind === "swarm" ? paths.swarm(space.id) : paths.work;
	}
}

function whereLabel(hit: SearchHit): string {
	switch (hit.space.kind) {
		case "channel":
			return translate("channels.name", { name: hit.space.name ?? "" });
		case "direct":
			return translate("search.where.direct");
		case "swarm":
			return translate("search.where.swarm");
		default:
			return translate("search.where.other");
	}
}

function metaLine(hit: SearchHit): string {
	return translate("search.hit.meta", {
		matches: translate(hit.matchCount === 1 ? "search.matches.one" : "search.matches.other", {
			count: hit.matchCount,
		}),
		replies: translate(hit.replyCount === 1 ? "threads.replies.one" : "threads.replies.other", {
			count: hit.replyCount,
		}),
		when: formatDateTime(hit.lastActivityAt),
	});
}

/** A hit as a row: its title (the first line of the thread's root), where it is, and the snippet in segments. */
export function toSearchHitViewModel(hit: SearchHit, selfId: string | null): SearchHitViewModel {
	return {
		id: hit.threadId,
		title: hit.title === "" ? translate("search.hit.untitled") : hit.title,
		where: whereLabel(hit),
		segments: parseSnippet(hit.snippet),
		meta: metaLine(hit),
		path: hitPath(hit, selfId),
	};
}

/** The same hit as one line of plain text, for the command centre. */
export function hitHint(hit: SearchHit): string {
	return `${whereLabel(hit)} · ${snippetText(hit.snippet)}`;
}

/** The query's operators as chips, each with the query that is left without it. */
export function toChipViewModels(query: string): SearchChipViewModel[] {
	return parseSearchQuery(query).chips.map((chip: SearchChip) => ({
		key: `${chip.start}:${chip.raw}`,
		raw: chip.raw,
		withoutQuery: removeSearchChip(query, chip),
	}));
}

/**
 * What the search has answered for `query`: still on its way until the answer for exactly this query is in (an
 * older query's answer is not shown for it), and failed when the read failed.
 */
export function toSearchState(
	results: SearchResults | null,
	status: "pending" | "done" | "failed" | null,
	query: string,
): "loading" | "ready" | "failed" {
	if (status === "failed") {
		return "failed";
	}
	return results?.query === cleanQuery(query) ? "ready" : "loading";
}

/** The hits of the command centre's search, one line each. */
export function toSearchPreviews(
	results: SearchResults | null,
	query: string,
	selfId: string | null,
): SearchPreview[] {
	if (results?.query !== cleanQuery(query)) {
		return [];
	}
	return results.hits.map((hit) => ({
		path: hitPath(hit, selfId),
		title: hit.title === "" ? translate("search.hit.untitled") : hit.title,
		hint: hitHint(hit),
	}));
}
