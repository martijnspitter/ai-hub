import type { MessageViewModel, PendingMessageViewModel } from "./message.types";

/** Where `j`, `k`, `g g` and `G` go from the open thread: paths in the thread list, empty where there is no such thread. */
export interface ThreadMoves {
	readonly previousPath: string;
	readonly nextPath: string;
	readonly firstPath: string;
	readonly lastPath: string;
}

/** A thread in the compact list beside an open thread (#159): its first line, who started it, replies, unread. */
export interface ThreadListItemViewModel {
	readonly id: string;
	/** The first line of its first message, as plain text. */
	readonly title: string;
	/** Who started it and its replies: "Anna · 3 replies". */
	readonly byline: string;
	/** "2 unread" while it has open inbox items; null otherwise. */
	readonly unread: string | null;
	readonly unreadCount: number;
	readonly isOpen: boolean;
}

/** The open thread (#159): its title, its messages and those on their way, and the compact list beside it. */
export interface OpenThreadViewModel {
	readonly id: string;
	/** The first line of its first message; empty until that has loaded. */
	readonly title: string;
	/** "Back to #dev": the back control below `lg`, where the thread takes the whole screen. */
	readonly backLabel: string;
	readonly status: "loading" | "ready" | "failed";
	/** The person hid the list with `[`. */
	readonly listHidden: boolean;
	/** Where closing the thread goes: its space. */
	readonly closePath: string;
	/** The view scope the list is hidden by (the toggle action's payload). */
	readonly listScope: string;
	/** Where `j`, `k`, `g g` and `G` go through the list. */
	readonly moves: ThreadMoves;
	readonly list: readonly ThreadListItemViewModel[];
	/** Oldest first, the first message included. */
	readonly messages: readonly MessageViewModel[];
	readonly pending: readonly PendingMessageViewModel[];
}
