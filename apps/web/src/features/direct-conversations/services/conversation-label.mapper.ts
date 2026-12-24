import { translate } from "@/core/i18n/translate";
import type { Actor } from "@/features/channels";
import type { ChatMe, DirectConversation } from "../types/direct-conversation.types";

/** Names a direct conversation by who else is in it: everyone but you and your agent. */
export function conversationLabel(
	conversation: DirectConversation,
	actors: Readonly<Record<string, Actor>>,
	me: ChatMe | null,
): string {
	const others = conversation.participantIds.filter(
		(id) => id !== me?.user.id && id !== me?.agent.id,
	);
	if (others.length === 0) {
		return me?.agent.display_name ?? "";
	}
	return others
		.map((id) => actors[id]?.display_name ?? translate("chat.someone"))
		.join(translate("chat.separator"));
}

/** The participants' handles, `@anna @bob/agent`. */
export function participantHandles(
	conversation: DirectConversation,
	actors: Readonly<Record<string, Actor>>,
): string {
	return conversation.participantIds
		.map((id) => actors[id])
		.filter((actor): actor is Actor => actor !== undefined)
		.map((actor) => translate("actor.handle", { handle: actor.handle }))
		.join(" ");
}
