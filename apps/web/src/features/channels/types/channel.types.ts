import type { components } from "@/shared/api/schema.gen";

/** Who wrote a message (`{type, id, handle, display_name}`, embedded so it never needs a lookup). */
export type Actor = components["schemas"]["Actor"];

/** Where in a diff a message is about (#444): a line, a range or a hunk of one file of one diff. */
export type MessageAnchor = components["schemas"]["DiffAnchor"];
/** The rows an anchor points at, as the hub copied them from the stored diff (plus rows around them with `context`). */
export type MessageQuote = components["schemas"]["DiffQuote"];

/** How a message was made (provenance): the agent harness, the repo its session works in, and its label. */
type Via = components["schemas"]["Via"];

/**
 * How much of a channel or thread needs your attention (#295), for you only: `normal`, `muted` (only asks and mentions)
 * or `following` (every message). A thread's own setting wins over its channel's.
 */
export type NotifyMode = "normal" | "muted" | "following";

/** Reads a mode the hub sent; one we don't know (the API says to tolerate them) is `normal`. */
export function toNotifyMode(mode: string | undefined): NotifyMode {
	return mode === "muted" || mode === "following" ? mode : "normal";
}

export interface Channel {
	readonly id: string;
	readonly name: string;
	readonly topic: string;
	/** Whether you are a member: the sidebar lists your channels, the picker behind "+" the others. */
	readonly isMember: boolean;
	readonly memberCount: number;
	/** The channel's repo (a normalised remote): the middle step of the repo cascade; omitted when it has none. */
	readonly repo?: string;
	/** An admin took the repo off the org's list (#617): the channel keeps it and reads it as removed. Omitted otherwise. */
	readonly repoRemoved?: boolean;
	/** Your own setting for it; omitted (read as `normal`) when the hub doesn't say. */
	readonly notify?: NotifyMode;
	/** Whether you starred it, as `list_channels` said when it was read; the stars feature keeps where stars stand now. */
	readonly starred?: boolean;
}

/**
 * A typed card on a message (ADR-0026): its catalog entry (`type@version`) and its data as the hub stored it.
 * Which types a client draws is its own business: unknown ones show the message body only.
 */
export interface Card {
	readonly type: string;
	readonly version: number;
	readonly data: unknown;
}

export interface Message {
	readonly id: string;
	/** The root message's id; equal to `id` for the message that starts the thread. */
	readonly threadId: string;
	/** The space the message is in (a channel or a direct conversation). */
	readonly channelId: string;
	readonly author: Actor;
	/** Markdown, as written. */
	readonly body: string;
	/** The ids of the people and agents it mentions, in order; omitted when there are none. */
	readonly mentions?: readonly string[];
	/** Omitted when the message has none. */
	readonly cards?: readonly Card[];
	/** The place in a diff it is about (#444); omitted on every other message and on a tombstone. */
	readonly anchor?: MessageAnchor;
	/** The rows of that place, as the hub copied them from the diff; omitted with the anchor. */
	readonly quote?: MessageQuote;
	readonly via: Via | null;
	readonly createdAt: string;
	/** 1 when posted, one more with every edit: the newer of two copies of a message has the higher version (#87). */
	readonly version: number;
	/** When the message was last edited; omitted until it is. */
	readonly editedAt?: string;
	/** Set when the message was deleted: it is a tombstone, and `body` is empty (#99). */
	readonly deleted?: MessageDeletion;
	/** Who reacted with what (#300), in the order each emoji was first used; omitted when there are none. */
	readonly reactions?: readonly Reaction[];
	/** The ask this message answers (#341), set by the hub; omitted on every other message and on a tombstone. */
	readonly answers?: MessageAnswers;
	/** Posted by the hub late (#309): the time its author scheduled it for; omitted for a message on time or sent live. */
	readonly scheduledFor?: string;
}

/** The ask a message answers: its question (empty once the question's message was deleted) and the answer as a reader sees it. */
export interface MessageAnswers {
	readonly askId: string;
	/** The message that asked the question: the ask's card. */
	readonly questionMessageId: string;
	/** The question as asked; empty once its message is deleted. */
	readonly question: string;
	readonly kind: "text" | "choice" | "approve";
	readonly answer: string;
	/** The option's label, "Approved" / "Denied", or the text. */
	readonly answerLabel: string;
	/** The note the answer came with (#406), Markdown; absent without. */
	readonly note?: string;
}

/** The reactions there are (add_reaction), in the order the web offers them. */
export const reactionEmojis = ["👍", "✅", "👀", "❤️", "🎉", "❓"] as const;

/** One emoji on a message and who reacted with it, earliest first. */
export interface Reaction {
	readonly emoji: string;
	readonly actors: readonly Actor[];
}

/** Who deleted a message, and when. */
export interface MessageDeletion {
	readonly at: string;
	readonly by: Actor;
}

/** Where a thread is in its life (#287): `open`, `closed` (done, or quiet for long) or `archived` (closed for a while, put away). */
type ThreadState = "open" | "closed" | "archived";

export interface ThreadSummary {
	/** The root message's id. */
	readonly id: string;
	readonly channelId: string;
	readonly root: Message;
	readonly replyCount: number;
	readonly lastActivityAt: string;
	/** The repo the thread works in, set by its first message and never changed; omitted when it has none. */
	readonly repo?: string;
	/** An admin took the repo off the org's list (#617): the thread keeps it and reads it as removed. Omitted otherwise. */
	readonly repoRemoved?: boolean;
	readonly state: ThreadState;
	/** Why it is closed (`manual` or `inactive`); omitted while it is open. */
	readonly closeReason?: "manual" | "inactive";
	readonly closedAt?: string;
	readonly archivedAt?: string;
	/** The hub's suggestion to close it: nothing is open in it (derived by the server, read with the thread). */
	readonly nothingOpen: boolean;
	/** Your own setting for the thread; omitted (read as `normal`) when the hub doesn't say. */
	readonly notify?: NotifyMode;
}

/** A thread and all its messages, oldest first. */
export interface ThreadWithMessages {
	readonly thread: ThreadSummary;
	readonly messages: readonly Message[];
}

/** A page of a space's (channel's or direct conversation's) threads, latest activity first. */
export interface ThreadsPage {
	readonly spaceId: string;
	readonly threads: readonly ThreadSummary[];
	/** The cursor for the next, older page; null when there are no older threads. */
	readonly nextCursor: string | null;
}

/** A channel and the first page of its threads, latest activity first. */
export interface ChannelWithThreads {
	readonly channel: Channel;
	readonly threads: readonly ThreadSummary[];
	readonly nextCursor: string | null;
}

/**
 * What the sidebar shows under a channel (#553): the threads of your unit (`mine`, newest activity of you or your agent
 * first), or when you have none there the channel's most recently active ones (`active`).
 */
export interface SidebarThreads {
	readonly kind: "mine" | "active";
	readonly threads: readonly ThreadSummary[];
}
