import { formatDateTime } from "@/core/i18n/format";
import { isTranslationKey, translate } from "@/core/i18n/translate";
import type { Message } from "@/features/channels";
import type { CardContext } from "../types/card.types";
import type { PendingMessage } from "../types/chat.types";
import type { MessageViewModel, PendingMessageViewModel } from "../types/message.types";
import { toCardViewModels } from "./card.mapper";

/** context: who is looking and an answer waiting for confirmation, for approval cards (#90). */
export function toMessageViewModel(message: Message, context?: CardContext): MessageViewModel {
	return {
		id: message.id,
		author: authorName(message.author),
		handle: translate("actor.handle", { handle: message.author.handle }),
		isAgent: message.author.type === "agent",
		provenance: provenance(message),
		time: formatDateTime(message.createdAt),
		edited:
			message.editedAt && !message.deleted
				? translate("message.edited", { time: formatDateTime(message.editedAt) })
				: null,
		body: message.body,
		cards: toCardViewModels(message.cards, context),
		deleted: message.deleted
			? translate("message.deleted", {
					by: authorName(message.deleted.by),
					time: formatDateTime(message.deleted.at),
				})
			: null,
	};
}

function authorName(author: Message["author"]): string {
	const owner = author.on_behalf_of;
	return owner
		? translate("message.onBehalfOf", { agent: author.display_name, owner: owner.display_name })
		: author.display_name;
}

function provenance({ via }: Message): string {
	const harness = via?.harness ?? "";
	const label = via?.label ?? "";
	if (harness && label) {
		return translate("message.provenance", { harness, label });
	}
	return harness || label;
}

export function toPendingMessageViewModel(message: PendingMessage): PendingMessageViewModel {
	const failure = message.failure;
	const key = failure ? `problem.${failure.code}` : "";
	return {
		clientId: message.clientId,
		author: message.author.display_name,
		handle: translate("actor.handle", { handle: message.author.handle }),
		body: message.body,
		failed: message.status === "failed",
		status: !failure
			? translate("chat.sending")
			: isTranslationKey(key)
				? translate(key)
				: failure.title,
		code: failure?.code ?? null,
		hint: failure?.hint ?? null,
	};
}
