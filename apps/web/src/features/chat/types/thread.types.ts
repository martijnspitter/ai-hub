import type { BadgeTone } from "@/shared/ui/badge";
import type { AuthorViewModel } from "./author.types";
import type { MessageViewModel, PendingMessageViewModel } from "./message.types";
import type { NotifyViewModel } from "./notify.types";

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
	/** "Closed" while the thread is closed (#287), "Archived" once it is put away; null while it is open. */
	readonly stateLabel: string | null;
}

/** The open thread (#159): its title, its messages and those on their way, and the compact list beside it. */
export interface OpenThreadViewModel {
	readonly id: string;
	/** The viewport is narrow: the details panel is a sheet (docs/design/04 §10a). */
	readonly narrow: boolean;
	/** The first line of its first message; empty until that has loaded. */
	readonly title: string;
	/** The repo the thread works in; empty when it has none. */
	readonly repo: string;
	readonly state: "open" | "closed" | "archived";
	/** "Closed" or "Archived" with when and why, as the mark's tooltip; empty while it is open. */
	readonly stateLabel: string;
	readonly stateHint: string;
	/** The hub suggests closing it: nothing is open in it ("Nothing open here · Close"). */
	readonly suggestClose: boolean;
	/** "Back to #dev": the back control below `lg`, where the thread takes the whole screen. */
	readonly backLabel: string;
	readonly status: "loading" | "ready" | "failed";
	/** The thread's mute and follow menu (#295). */
	readonly notify: NotifyViewModel;
	/** The person hid the list with `[`. */
	readonly listHidden: boolean;
	/** Where closing the thread (`Esc`) goes: its space, or the thread itself while its details panel is open. */
	readonly closePath: string;
	/** `?panel=thread` is in the URL: the details panel shows below `xl` too (as a sheet). */
	readonly panelOpen: boolean;
	/** The thread with its details panel shown, or without it while it is shown. */
	readonly panelPath: string;
	/** The message the thread opens at (`?message=`, a search result), empty when it opens at its newest. */
	readonly focusedMessageId: string;
	/** The message whose reaction picker is open (`r`); empty when none is. */
	readonly reactingMessageId: string;
	/** The view scope the list is hidden by (the toggle action's payload). */
	readonly listScope: string;
	/** Where `j`, `k`, `g g` and `G` go through the list. */
	readonly moves: ThreadMoves;
	readonly list: readonly ThreadListItemViewModel[];
	/** Oldest first, the first message included. */
	readonly messages: readonly MessageViewModel[];
	readonly pending: readonly PendingMessageViewModel[];
	/** Ids of the messages I posted in it, for the working line's "your message is next" (#384). */
	readonly myMessageIds: ReadonlySet<string>;
	readonly panel: ThreadPanelViewModel;
}

/** The side panel of an open thread (Quiet's details panel): who is in it, what it links to and how the work went. */
export interface ThreadPanelViewModel {
	/** Everyone who wrote in the thread, in the order they first did. */
	readonly participants: readonly { readonly key: string; readonly author: AuthorViewModel }[];
	/** The pull requests and issues its link cards point at, once each. */
	readonly linked: readonly {
		readonly key: string;
		readonly title: string;
		readonly where: string;
		readonly kind: string;
		readonly url: string;
		readonly state: { readonly label: string; readonly tone: BadgeTone } | null;
	}[];
	/** The session log: every status card, oldest first. */
	readonly log: readonly {
		readonly key: string;
		readonly title: string;
		readonly state: string;
		readonly tone: BadgeTone;
		readonly time: string;
	}[];
}
