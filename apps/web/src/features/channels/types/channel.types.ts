import type { components } from "@/shared/api/schema.gen";

/** Who wrote a message (`{type, id, handle, display_name}`, embedded so it never needs a lookup). */
export type Actor = components["schemas"]["Actor"];

/** How a message was made (provenance): the agent harness, the repo its session works in, and its label. */
export type Via = components["schemas"]["Via"];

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
	/** Your own setting for it; omitted (read as `normal`) when the hub doesn't say. */
	readonly notify?: NotifyMode;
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
	/** Omitted when the message has none. */
	readonly cards?: readonly Card[];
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
}

/** The reactions there are (add_reaction), in the order the web offers them. */
export const reactionEmojis = ["👍", "✅", "👀", "❤️", "🎉", "❓"] as const;
export type ReactionEmoji = (typeof reactionEmojis)[number];

/** One emoji on a message and who reacted with it, earliest first. */
export interface Reaction {
	readonly emoji: string;
	readonly actors: readonly Actor[];
}

/** Payload of the `reaction.added` and `reaction.removed` events (messaging/domain.ReactionAdded, ReactionRemoved): the event's actor reacted. */
export interface ReactionChangedPayload {
	readonly message_id: string;
	readonly thread_id: string;
	readonly space_id: string;
	readonly emoji: string;
}

/** Who deleted a message, and when. */
export interface MessageDeletion {
	readonly at: string;
	readonly by: Actor;
}

/** Where a thread is in its life (#287): `open`, `closed` (done, or quiet for long) or `archived` (closed for a while, put away). */
export type ThreadState = "open" | "closed" | "archived";

export interface ThreadSummary {
	/** The root message's id. */
	readonly id: string;
	readonly channelId: string;
	readonly root: Message;
	readonly replyCount: number;
	readonly lastActivityAt: string;
	/** The repo the thread works in, set by its first message and never changed; omitted when it has none. */
	readonly repo?: string;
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

/** Payload of the `channel.created` event (apps/hub/internal/server/modules/messaging/domain.ChannelCreated). */
export interface ChannelCreatedPayload {
	readonly space_id: string;
	readonly name: string;
	readonly topic?: string;
	readonly created_by: string;
	readonly repo?: string;
}

/** Payload of the `channel.repo_set` event (messaging/domain.ChannelRepoSet): `repo` is absent when it was cleared. */
export interface ChannelRepoSetPayload {
	readonly space_id: string;
	readonly repo?: string;
	readonly set_by: string;
}

/** Payload of the `message.posted` event (apps/hub/internal/server/modules/messaging/domain.MessagePosted). */
export interface MessagePostedPayload {
	readonly message_id: string;
	readonly thread_id: string;
	readonly space_id: string;
	readonly author_id: string;
	readonly body: string;
	readonly mentions?: readonly string[];
	readonly cards?: readonly Card[];
	/** The repo of the thread this message starts. */
	readonly repo?: string;
	/** The ask this message answers (#341); its `question` is empty here, the question is `answers_question`. */
	readonly answers?: {
		readonly ask_id: string;
		readonly question_message_id: string;
		readonly question: string;
		readonly kind: string;
		readonly answer: string;
		readonly answer_label: string;
	};
	/** The question `answers` answers; the hub clears it when the question's message is deleted. */
	readonly answers_question?: string;
}

/** Payload of the `message.edited` event (apps/hub/internal/server/modules/messaging/domain.MessageEdited): the message as it is now. */
export interface MessageEditedPayload {
	readonly message_id: string;
	readonly thread_id: string;
	readonly space_id: string;
	readonly author_id: string;
	readonly body: string;
	readonly mentions?: readonly string[];
	readonly cards?: readonly Card[];
	readonly version: number;
}

/**
 * Payload of the `message.card_updated` event (apps/hub/internal/server/modules/messaging/domain.MessageCardUpdated): the hub updated
 * one of its own cards on the message (an ask's approval card, #90). Not an edit by the author: no edited time.
 */
export interface MessageCardUpdatedPayload {
	readonly message_id: string;
	readonly thread_id: string;
	readonly space_id: string;
	readonly author_id: string;
	readonly cards?: readonly Card[] | null;
	readonly version: number;
}

/** Payload of the `message.deleted` event (apps/hub/internal/server/modules/messaging/domain.MessageDeleted); its actor deleted it. */
export interface MessageDeletedPayload {
	readonly message_id: string;
	readonly thread_id: string;
	readonly space_id: string;
	readonly author_id: string;
}

/** Payload of the `space.member_joined` and `space.member_left` events (messaging/domain.MemberJoined, MemberLeft). */
export interface MemberChangedPayload {
	readonly space_id: string;
	readonly actor_id: string;
}

/** Payload of the `thread.closed` event (messaging/domain.ThreadClosed): `closed_by` is absent when the hub closed it. */
export interface ThreadClosedPayload {
	readonly thread_id: string;
	readonly space_id: string;
	readonly reason: "manual" | "inactive";
	readonly closed_by?: string;
}

/** Payload of `thread.reopened`, `thread.archived` and `thread.unarchived` (messaging/domain). */
export interface ThreadStateChangedPayload {
	readonly thread_id: string;
	readonly space_id: string;
}

/** Payload of `space.notify_set` (inbox/domain.SpaceNotifySet): visible to your own unit only. */
export interface SpaceNotifySetPayload {
	readonly actor_id: string;
	readonly space_id: string;
	readonly mode: string;
}

/** Payload of `thread.notify_set` (inbox/domain.ThreadNotifySet). */
export interface ThreadNotifySetPayload {
	readonly actor_id: string;
	readonly thread_id: string;
	readonly mode: string;
}
