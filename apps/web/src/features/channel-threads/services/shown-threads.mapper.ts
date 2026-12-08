import type { ThreadSummary } from "@/features/channels";

/** How many threads the sidebar shows under a channel (#553). */
export const SHOWN_THREADS = 5;

/** What the hub said the sidebar lists for a channel: whose threads they are, and their ids in the order shown. */
export interface ListedThreads {
	readonly kind: "mine" | "active";
	readonly ids: readonly string[];
}

/**
 * The threads under a channel (#553): at most `SHOWN_THREADS`, archived ones never. Your unit's threads come first,
 * in the order the hub (and later events) gave them; when you have none there, the channel's most recently active
 * ones. `all` is every thread known, latest activity first, so the "most active" follow the events by themselves.
 */
export function shownThreads(
	channelId: string,
	listed: ListedThreads | undefined,
	all: readonly ThreadSummary[],
	byId: Readonly<Record<string, ThreadSummary | undefined>>,
): ThreadSummary[] {
	if (listed?.kind === "mine") {
		return listed.ids
			.map((id) => byId[id])
			.filter((thread): thread is ThreadSummary => thread !== undefined)
			.filter((thread) => thread.channelId === channelId && thread.state !== "archived")
			.slice(0, SHOWN_THREADS);
	}
	return all
		.filter((thread) => thread.channelId === channelId && thread.state !== "archived")
		.slice(0, SHOWN_THREADS);
}
