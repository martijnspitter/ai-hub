import type { Actor } from "../types/chat.types";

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
		...(input.clientId ? { clientId: input.clientId } : {}),
	};
}
