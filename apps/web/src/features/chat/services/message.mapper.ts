import { formatDateTime } from "@/core/i18n/format";
import { isTranslationKey, translate } from "@/core/i18n/translate";
import { toAnswerLine } from "@/features/asks";
import type { CardContext } from "@/features/cards";
import { toCardViewModels } from "@/features/cards";
import type { Message } from "@/features/channels";
import { panelValue, withPanel } from "@/shared/lib/panel";
import { shortRepo } from "@/shared/lib/repos";
import type { PendingMessage } from "../types/chat.types";
import type { MessageViewModel, PendingMessageViewModel } from "../types/message.types";
import { toAuthorViewModel } from "./author.mapper";
import { toReactionChips, toReactionChoices } from "./reaction.mapper";

/** context: who is looking and an answer waiting for confirmation, for approval cards (#90). */
export function toMessageViewModel(
	message: Message,
	context?: CardContext,
	threadPath = "",
): MessageViewModel {
	return {
		id: message.id,
		author: toAuthorViewModel(message.author, context?.meId ?? null),
		provenance: provenance(message),
		time: formatDateTime(message.createdAt),
		continued: false,
		edited:
			message.editedAt && !message.deleted
				? translate("message.edited", { time: formatDateTime(message.editedAt) })
				: null,
		scheduledFor: message.scheduledFor
			? translate("scheduled.postedLate", { time: formatDateTime(message.scheduledFor) })
			: null,
		// A command's result card holds the headline (#752): it takes the body's place.
		body: message.cards?.some((c) => `${c.type}@${c.version}` === "command_result@1")
			? ""
			: message.body,
		mentions: message.mentions ?? [],
		answer: toAnswerLine(message, threadPath),
		cards: toCardViewModels(
			message.cards,
			context,
			threadPath === "" ? null : withPanel(threadPath, panelValue.overview),
			message.body,
			message.id,
			{ threadId: message.threadId, threadPath },
		),
		deleted: message.deleted
			? translate("message.deleted", {
					by: authorName(message.deleted.by),
					time: formatDateTime(message.deleted.at),
				})
			: null,
		reactions: toReactionChips(message.reactions, context?.meId ?? null),
		choices: toReactionChoices(message, context?.meId ?? null),
	};
}

/** Messages from the same author this close together share one header (#159). */
const sharedHeaderWindowMs = 5 * 60 * 1000;

/**
 * A thread's messages, oldest first: a message continues the one before it (and shows no header of its own) when the
 * same author wrote both within five minutes and neither was deleted. `threadPath` is where an answer's question is
 * linked (#387).
 */
export function toThreadMessageViewModels(
	messages: readonly Message[],
	context?: CardContext,
	threadPath = "",
): MessageViewModel[] {
	return messages.map((message, index) => {
		const previous = index > 0 ? messages[index - 1] : undefined;
		const gap = previous
			? Date.parse(message.createdAt) - Date.parse(previous.createdAt)
			: Number.NaN;
		const continued =
			previous !== undefined &&
			previous.author.id === message.author.id &&
			!previous.deleted &&
			!message.deleted &&
			gap >= 0 &&
			gap <= sharedHeaderWindowMs;
		return { ...toMessageViewModel(message, context, threadPath), continued };
	});
}

function authorName(author: Message["author"]): string {
	const owner = author.on_behalf_of;
	return owner
		? translate("message.onBehalfOf", { agent: author.display_name, owner: owner.display_name })
		: author.display_name;
}

/**
 * "pi · work mode · session 9x4k2p · acme/web-app · #94 agent tokens": the harness, the mode and the id of the session
 * (the hub's own record of it, #184, #276), the repo the session works in, and its label (#139).
 */
function provenance({ via }: Message): string {
	const [first = "", ...rest] = [
		via?.harness,
		via?.mode && translate(`work.mode.${via.mode}`),
		via?.session_id && translate("message.session", { id: via.session_id.slice(-6) }),
		via?.repo && shortRepo(via.repo),
		via?.label,
	].filter((part): part is string => Boolean(part));
	return rest.reduce(
		(soFar, part) => translate("message.provenance", { provenance: soFar, part }),
		first,
	);
}

/** meId: who is looking (the web posts as the signed-in person, so normally the author: "You"). */
export function toPendingMessageViewModel(
	message: PendingMessage,
	meId: string | null,
): PendingMessageViewModel {
	const failure = message.failure;
	const key = failure ? `problem.${failure.code}` : "";
	return {
		clientId: message.clientId,
		author: toAuthorViewModel(message.author, meId),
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
