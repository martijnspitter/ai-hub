import type {
	CommandItemAction,
	CommandViewData,
	CommandViewItem,
} from "@/core/actions/command-view";
import { formatDateTime } from "@/core/i18n/format";
import { translate } from "@/core/i18n/translate";
import { type Actor, type Channel, type ThreadSummary, toThreadTitle } from "@/features/channels";
import type { ChatMe, DirectConversation } from "@/features/direct-conversations";
import { conversationLabel } from "@/features/direct-conversations";
import { panelValue, withPanel } from "@/shared/lib/panel";
import { paths } from "@/shared/lib/paths";
import { parseSearchQuery, removeSearchChip, type SearchChip } from "@/shared/lib/search-query";
import { parseSnippet, snippetText } from "@/shared/lib/search-snippet";
import type {
	SearchChipViewModel,
	SearchContext,
	SearchContextViewModel,
	SearchHit,
	SearchPreview,
	SearchResults,
} from "../types/search.types";

/** The query as a person typed it, trimmed: what is sent, and what an empty search is. */
export const cleanQuery = (query: string) => query.trim();

/** The thread a hit is in, with no message to scroll to. A swarm channel is read-only: its page. */
function hitThreadPath(hit: SearchHit, selfId: string | null): string {
	const { space, threadId } = hit;
	switch (space.kind) {
		case "channel":
			return space.name ? paths.channelThread(space.name, threadId) : paths.work;
		case "direct":
			return space.id === selfId
				? paths.meThread(threadId)
				: paths.conversationThread(space.id, threadId);
		default:
			return space.kind === "swarm" ? paths.swarm(space.id) : paths.work;
	}
}

/** The thread a hit is in, opened at its matching message. A swarm channel is read-only and has no message to open. */
export function hitPath(hit: SearchHit, selfId: string | null): string {
	const path = hitThreadPath(hit, selfId);
	return hit.space.kind === "channel" || hit.space.kind === "direct"
		? path === paths.work
			? path
			: paths.atMessage(path, hit.messageId)
		: path;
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

/** The same hit as one line of plain text, for the command centre. */
function hitHint(hit: SearchHit): string {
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

/** The accessory option that searches everywhere, and the one for direct conversations. */
export const whereAll = "all";
export const whereDirect = "direct";
const channelPrefix = "channel:";

/** What is sent to the hub: the typed query, narrowed to a channel when the "where" dropdown names one. Empty when nothing is typed. */
export function toSearchRequestQuery(query: string, where: string): string {
	const typed = cleanQuery(query);
	if (typed === "") {
		return "";
	}
	return where.startsWith(channelPrefix)
		? `${typed} in:#${where.slice(channelPrefix.length)}`
		: typed;
}

/** The "where" dropdown: everywhere, direct conversations, and each channel. */
export function toWhereOptions(channelNames: readonly string[]) {
	return [
		{ id: whereAll, label: translate("search.where.all") },
		{ id: whereDirect, label: translate("search.where.directOption") },
		...channelNames.map((name) => ({
			id: `${channelPrefix}${name}`,
			label: translate("channels.name", { name }),
		})),
	];
}

export interface RecentThreadsInput {
	readonly channels: readonly Channel[];
	readonly conversations: readonly DirectConversation[];
	readonly self: DirectConversation | null;
	readonly actors: Readonly<Record<string, Actor>>;
	readonly me: ChatMe | null;
	readonly threads: readonly ThreadSummary[];
	readonly origin: string;
	/**
	 * What the quiet read of the idle state found (`recentQuery`): threads the app hasn't loaded yet, such as on a fresh
	 * page. The app's own threads win where both know one.
	 */
	readonly found?: readonly SearchHit[];
}

/** How many recent threads the idle search view lists. */
export const maxRecentThreads = 10;
/** The one quiet read of the idle state: operators only, so every open thread, the latest activity first. */
export const recentQuery = "is:open";

interface Recent {
	readonly id: string;
	readonly label: string;
	readonly where: string;
	readonly path: string;
	readonly at: string;
}

function recentItem(recent: Recent, origin: string): CommandViewItem {
	const { path } = recent;
	return {
		id: recent.id,
		label: recent.label,
		hint: translate("search.recent.hint", { where: recent.where, when: formatDateTime(recent.at) }),
		actions: {
			primary: {
				actionId: "search.openResult",
				data: { path },
				label: "actions.search.openResult",
			},
			secondary: {
				actionId: "search.openResultInPanel",
				data: { path: withPanel(path, panelValue.overview) },
				label: "actions.search.openResultInPanel",
				stays: true,
			},
			more: [
				{
					actionId: "search.copyLink",
					data: { text: `${origin}${path}` },
					label: "actions.search.copyLink",
					stays: true,
				},
			],
		},
	};
}

/**
 * The idle state of the search view: your latest threads in your channels and conversations, newest activity first (archived
 * ones are put away), at most ten, each hinted with its space ("#dev", "Direct with Bob") and its last activity.
 */
export function toRecentThreadItems(input: RecentThreadsInput): CommandViewItem[] {
	const { channels, conversations, self, actors, me, threads, origin, found = [] } = input;
	const spaces = new Map<string, { label: string; path: (threadId: string) => string }>();
	for (const channel of channels) {
		spaces.set(channel.id, {
			label: translate("channels.name", { name: channel.name }),
			path: (threadId) => paths.channelThread(channel.name, threadId),
		});
	}
	for (const conversation of conversations) {
		const isSelf = conversation.id === self?.id;
		spaces.set(conversation.id, {
			label: isSelf ? translate("nav.me") : conversationLabel(conversation, actors, me),
			path: (threadId) =>
				isSelf ? paths.meThread(threadId) : paths.conversationThread(conversation.id, threadId),
		});
	}
	const recents = new Map<string, Recent>();
	for (const summary of threads) {
		const space = spaces.get(summary.channelId);
		const title = toThreadTitle(summary.root);
		if (summary.state !== "archived" && space && title !== "") {
			recents.set(summary.id, {
				id: summary.id,
				label: title,
				where: space.label,
				path: space.path(summary.id),
				at: summary.lastActivityAt,
			});
		}
	}
	for (const hit of found) {
		const path = hitThreadPath(hit, self?.id ?? null);
		if (
			!recents.has(hit.threadId) &&
			hit.title !== "" &&
			path !== paths.work &&
			hit.state !== "archived"
		) {
			recents.set(hit.threadId, {
				id: hit.threadId,
				label: hit.title,
				where: whereLabel(hit),
				path,
				at: hit.lastActivityAt,
			});
		}
	}
	return [...recents.values()]
		.sort((a, b) => b.at.localeCompare(a.at))
		.slice(0, maxRecentThreads)
		.map((recent) => recentItem(recent, origin));
}

/**
 * "Ask my agent about this" (#444): your own agent is asked about the message that matched, in its thread, which then
 * opens. Only where you can post: a channel or a direct conversation (a swarm's channel is read-only).
 */
function askAgentActions(hit: SearchHit, selfId: string | null): readonly CommandItemAction[] {
	if (hit.space.kind !== "channel" && hit.space.kind !== "direct") {
		return [];
	}
	return [
		{
			actionId: "search.askAgent",
			data: { messageId: hit.messageId, path: hitThreadPath(hit, selfId) },
			label: "actions.search.askAgent",
		},
	];
}

/** A hit as a row of the command centre's search view, with the actions `↵`, `⌘↵` and `⌘K` run on it. */
function toSearchViewItem(hit: SearchHit, selfId: string | null, origin: string): CommandViewItem {
	const path = hitPath(hit, selfId);
	return {
		id: hit.threadId,
		label: hit.title === "" ? translate("search.hit.untitled") : hit.title,
		hint: translate("search.view.hint", {
			where: whereLabel(hit),
			when: formatDateTime(hit.lastActivityAt),
			matches: translate(hit.matchCount === 1 ? "search.matches.one" : "search.matches.other", {
				count: hit.matchCount,
			}),
		}),
		actions: {
			primary: {
				actionId: "search.openResult",
				data: { path },
				label: "actions.search.openResult",
			},
			secondary: {
				actionId: "search.openResultInPanel",
				data: { path: withPanel(path, panelValue.overview) },
				label: "actions.search.openResultInPanel",
				stays: true,
			},
			more: [
				...askAgentActions(hit, selfId),
				{
					actionId: "search.copyLink",
					data: { text: `${origin}${path}` },
					label: "actions.search.copyLink",
					stays: true,
				},
			],
		},
		detail: { threadId: hit.threadId, messageId: hit.messageId, snippet: hit.snippet },
	};
}

export interface SearchViewInput {
	readonly results: SearchResults | null;
	readonly status: "pending" | "done" | "failed" | null;
	/** What the person typed. */
	readonly query: string;
	/** The "where" option chosen. */
	readonly where: string;
	readonly channelNames: readonly string[];
	readonly selfId: string | null;
	readonly origin: string;
	/** The rows of the idle state: recent threads. */
	readonly recents?: readonly CommandViewItem[];
}

/** What the search view lists for the typed query and the "where" dropdown. */
export function toSearchViewData(input: SearchViewInput): CommandViewData {
	const { results, status, query, where, channelNames, selfId, origin, recents = [] } = input;
	const base = {
		chips: toChipViewModels(query).map((chip) => ({
			key: chip.key,
			label: chip.raw,
			withoutQuery: chip.withoutQuery,
		})),
		options: toWhereOptions(channelNames),
	};
	const sent = toSearchRequestQuery(query, where);
	if (sent === "") {
		return { ...base, state: "idle", items: recents };
	}
	const state = toSearchState(results, status, sent);
	const hits =
		state === "ready" && results
			? results.hits.filter((hit) => where !== whereDirect || hit.space.kind === "direct")
			: [];
	return { ...base, state, items: hits.map((hit) => toSearchViewItem(hit, selfId, origin)) };
}

/**
 * The detail pane: the best matching message (its snippet, with the matches marked) and the message before and after it as
 * plain text. A context that is for another hit than the one shown has nothing to show yet.
 */
export function toSearchContextViewModel(
	context: SearchContext | null,
	threadId: string,
	messageId: string,
	snippet: string,
): SearchContextViewModel {
	if (context?.threadId !== threadId || context.messageId !== messageId) {
		return { before: [], match: null, after: [] };
	}
	const index = context.messages.findIndex((message) => message.id === messageId);
	if (index < 0) {
		return { before: [], match: null, after: [] };
	}
	const at = (position: number) => {
		const message = context.messages[position];
		return message ? [{ id: message.id, author: message.author, text: message.body }] : [];
	};
	const matched = context.messages[index];
	return {
		before: at(index - 1),
		match: matched
			? { id: matched.id, author: matched.author, segments: parseSnippet(snippet) }
			: null,
		after: at(index + 1),
	};
}
