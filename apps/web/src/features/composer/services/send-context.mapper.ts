import type { Actor } from "@/features/channels";
import type { SendTarget } from "../types/composer.types";

export interface SendContextInput {
	readonly kind: "channel" | "direct";
	readonly spaceId: string;
	/** Reply in this thread; null starts a new one. */
	readonly threadId: string | null;
	readonly body: string;
	readonly author: Actor;
	/** The open text ask for you in the thread this reply answers (#271). */
	readonly answersAskId?: string;
	/** A new thread in a channel only (#522): the repo chosen for it. */
	readonly repo?: string;
	/** Send later (#309): the time the hub posts it, RFC 3339. */
	readonly sendAt?: string;
	/** Who the message is for, by handle (#833). */
	readonly addressed?: readonly string[];
	/** A refused message sent again keeps its first idempotency key. */
	readonly clientId?: string;
}

/** What `message.send` needs, as the action context's data (see `actions/message.action.ts`). */
export function toSendContext(input: SendContextInput): Record<string, string> {
	return {
		kind: input.kind,
		spaceId: input.spaceId,
		threadId: input.threadId ?? "",
		body: input.body,
		authorType: input.author.type,
		authorId: input.author.id,
		authorHandle: input.author.handle,
		authorName: input.author.display_name,
		...(input.answersAskId ? { answersAskId: input.answersAskId } : {}),
		...(input.repo ? { repo: input.repo } : {}),
		...(input.sendAt ? { sendAt: input.sendAt } : {}),
		...(input.addressed?.length ? { addressed: input.addressed.join(",") } : {}),
		...(input.clientId ? { clientId: input.clientId } : {}),
	};
}

/**
 * The id of the space a composer's target is, when it exists: a channel, a direct conversation, or the conversation with
 * your own agent once it has started. Null for that conversation's very first message, which starts it.
 */
export function knownSpaceIdOf(target: SendTarget): string | null {
	if (target.kind === "channel") {
		return target.channelId;
	}
	if (target.kind === "direct") {
		return target.conversationId;
	}
	return target.conversationId ? target.conversationId : null;
}
