/** One thread under a channel in the sidebar (#553). */
export interface ChannelThreadRowViewModel {
	/** The thread's id (its root message), also the row's id in the sidebar's keyboard selection. */
	readonly id: string;
	/** The first line of the thread, as the thread list shows it. */
	readonly title: string;
	/** Open inbox items in it; 0 hides the marker. */
	readonly unread: number;
	/** A muted thread has no count: a dot says a mention or ask is waiting (#295). */
	readonly dot: boolean;
	/** "3 unread", for the marker's label; null without a count. */
	readonly unreadLabel: string | null;
	/** An agent is at work in it (#332). */
	readonly working: boolean;
	/** "Closed" for a closed thread; null while it is open. */
	readonly closedLabel: string | null;
}

/** What the sidebar shows under a channel: nothing while folded, the rows once loaded. */
export interface ChannelThreadsViewModel {
	readonly state: "folded" | "loading" | "ready";
	readonly rows: readonly ChannelThreadRowViewModel[];
	/** "More in #dev": opens the channel. */
	readonly moreLabel: string;
	readonly listLabel: string;
}
