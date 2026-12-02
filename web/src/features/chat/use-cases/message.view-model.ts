import { formatDateTime } from "@/core/i18n/format";
import { isTranslationKey, translate } from "@/core/i18n/translate";
import type { Message } from "@/features/channels";
import type { PendingMessage } from "../types/chat.types";
import { type CardContext, type CardViewModel, toCardViewModels } from "./card.view-model";

/** A message as the views show it, with provenance like `hub read`: author (@handle) · harness · label · time. */
export interface MessageViewModel {
	readonly id: string;
	/** Who wrote it; an agent with the person it acts for, e.g. "Anna's agent · on behalf of Anna" (ADR-0027). */
	readonly author: string;
	readonly handle: string;
	readonly isAgent: boolean;
	/** Harness and session label, e.g. "claude-code · #13 agent CLI"; empty for messages without provenance. */
	readonly provenance: string;
	readonly time: string;
	/** "edited 10:40" once the message was edited (#87); otherwise null. */
	readonly edited: string | null;
	readonly body: string;
	/** The cards this client draws, below the body; others are left out (the body stands for them). */
	readonly cards: readonly CardViewModel[];
	/** For a deleted message, its tombstone instead of a body and cards: "Message deleted by Bob · …"; otherwise null. */
	readonly deleted: string | null;
}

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

/** A message on its way, or one the hub refused (with its problem: what went wrong and how to fix it). */
export interface PendingMessageViewModel {
	readonly clientId: string;
	readonly author: string;
	readonly handle: string;
	readonly body: string;
	readonly failed: boolean;
	/** "Sending…", or the problem in words. */
	readonly status: string;
	readonly code: string | null;
	readonly hint: string | null;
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
