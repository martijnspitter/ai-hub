import type { EventRunRow } from "@/features/cards";
import type { MessageViewModel, PendingMessageViewModel } from "@/features/messages";
import type { NotifyViewModel } from "@/features/notifications";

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
	/** The repo in its short form (`acme/web-app`); empty when it has none. */
	readonly repoLabel: string;
	/** An admin took the repo off the org's list (#617): the header says "removed" beside it. */
	readonly repoRemoved: boolean;
	/** What the repo says on hover: the whole remote. */
	readonly repoHint: string;
	readonly state: "open" | "closed" | "archived";
	/** "Closed" or "Archived" with when and why, as the mark's tooltip; empty while it is open. */
	readonly stateLabel: string;
	readonly stateHint: string;
	/** The hub suggests closing it: nothing is open in it ("Nothing open here · Close"). */
	readonly suggestClose: boolean;
	/** "Back to #dev": the back control below `lg`, where the thread takes the whole screen. */
	readonly backLabel: string;
	/** Where the thread is, as a list says it (`#dev`): what a message scheduled for it names (#309). */
	readonly spaceTitle: string;
	readonly status: "loading" | "ready" | "failed";
	/** The thread's mute and follow menu (#295). */
	readonly notify: NotifyViewModel;
	/** The person hid the list with `[`. */
	readonly listHidden: boolean;
	/** Where closing the thread (`Esc`) goes: its space, or the thread itself while its details panel is open. */
	readonly closePath: string;
	/** `?panel=overview` is in the URL: the Overview shows below `xl` too (as a sheet). */
	readonly panelOpen: boolean;
	/** The thread's own path (without a panel or message), where a jump to one of its messages starts. */
	readonly threadPath: string;
	/** The viewport has room for the panel beside the thread (`xl`): its toggle hides it there instead of opening a sheet. */
	readonly panelWide: boolean;
	/** The person hid the panel beside the thread (from `xl`, #546). */
	readonly panelHidden: boolean;
	/** The panel is on screen: beside the thread unless the person hid it (wide), or the sheet `?panel=` opened. */
	readonly panelShown: boolean;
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
	/** `messages` as the list draws them: the hub's event lines (#636) apart, folded when there are many. */
	readonly rows: readonly EventRunRow<MessageViewModel>[];
	readonly pending: readonly PendingMessageViewModel[];
	readonly myUserId: string | null; // who you are, for what waits on you in the Overview
	/** Ids of the messages I posted in it, for the working line's "your message is next" (#384). */
	readonly myMessageIds: ReadonlySet<string>;
}
