import type { CommandFailure } from "@/core/commands/command";
import type { Actor } from "@/features/channels";

export type { Actor };

/** A direct conversation between people and/or agents. Each participant's unit (person + agent) can see it. */
export interface DirectConversation {
	readonly id: string;
	/** Actor ids, as the events name them; profiles live in the actors map. */
	readonly participantIds: readonly string[];
	readonly createdAt: string;
	/** When the last message was posted; null before the first one. */
	readonly lastActivityAt: string | null;
}

/** A direct conversation with its participants' profiles, as `list_direct_conversations` returns it. */
export interface DirectConversationSnapshot {
	readonly conversation: DirectConversation;
	readonly participants: readonly Actor[];
	/** Whether you starred it, as the list said: seeds the stars feature, which keeps where stars stand now. */
	readonly starred: boolean;
}

/** Someone in the org (`list_users`); their agent is `@<handle>/agent`. */
export interface Person {
	readonly id: string;
	readonly handle: string;
	readonly displayName: string;
}

/** Who the web acts as (always the signed-in person) and the other half of their unit, their agent. */
export interface ChatMe {
	readonly actor: Actor;
	readonly user: Actor;
	readonly agent: Actor;
}

/**
 * Where the chat posts: a channel, a direct conversation, or the conversation with your own agent (which starts with
 * its first message).
 */
export type ChatSpace =
	| { readonly kind: "channel"; readonly channel: string }
	| { readonly kind: "direct"; readonly conversationId: string }
	| { readonly kind: "self" };

/** A message being sent: shown at once, replaced by the real one when `message.posted` arrives (ADR-0018). */
export interface PendingMessage {
	/** The command's idempotency key: retrying sends the same key, so the hub posts it once. */
	readonly clientId: string;
	readonly spaceId: string;
	/** The thread replied in; null for a new top-level message. */
	readonly threadId: string | null;
	readonly author: Actor;
	readonly body: string;
	readonly createdAt: string;
	readonly status: "sending" | "failed";
	readonly failure: CommandFailure | null;
	/** Set once the hub accepted it; the pending message disappears when that message shows up. */
	readonly messageId: string | null;
	/** The repo the new thread was started with (#522); kept so a retry sends it again. Omitted when none was chosen. */
	readonly repo?: string;
	/** The agents a direct message was for (#833); kept so a retry names them again. */
	readonly addressed?: readonly string[];
}

/** What a post command needs: where, what, and who to show it from until the event arrives. */
export interface SendInput {
	readonly spaceId: string;
	readonly threadId: string | null;
	readonly body: string;
	readonly author: Actor;
	/** A reply only: the open text ask for you in the thread that this reply answers (`answers_ask_id`, #271). */
	readonly answersAskId?: string;
	/** A new thread in a channel only (#522): the repo chosen for it, a normalised remote. Omitted follows the channel's. */
	readonly repo?: string;
	/** Hold it for the hub to post then, as you (#309, RFC 3339): the commands answer with the scheduled message's id. */
	readonly sendAt?: string;
	/** A new thread in a direct conversation only (#833): the handles of the agents it is for (`addressed`). */
	readonly addressed?: readonly string[];
}

/** Where a link in the chat goes: a space's chat, optionally with one of its threads open. */
export type SpaceLink =
	| { readonly kind: "channel"; readonly channel: string }
	| { readonly kind: "direct"; readonly conversationId: string }
	| { readonly kind: "self" };

/** What is typed into a composer (or the new conversation's handles), and where its caret and suggestions are. */
export interface Draft {
	readonly text: string;
	readonly caret: number;
	/** The highlighted suggestion. */
	readonly active: number;
	/** Where the mention whose suggestions were dismissed (escape) starts; null when none were. */
	readonly dismissedAt: number | null;
	/** Where to put the caret once a completed mention has rendered; null otherwise. */
	readonly caretAfterRender: number | null;
	/** "Reply without answering" (#271): the reply doesn't answer the open text ask it would. */
	readonly withoutAnswer: boolean;
}
