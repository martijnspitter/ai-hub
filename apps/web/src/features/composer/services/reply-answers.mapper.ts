import { translate } from "@/core/i18n/translate";
import type { ThreadTextAsk } from "@/features/inbox";

/** What the composer says about the ask a reply would answer (#271), and how to switch that off. */
export interface ReplyAnswersViewModel {
	readonly line: string;
	readonly toggleLabel: string;
}

/**
 * The open text ask for you in the thread that this reply answers: the newest one, unless the draft says
 * "reply without answering". The hub decides in the end; this is what the composer predicts and sends.
 */
export function answersAskIdOf(
	asks: readonly ThreadTextAsk[],
	withoutAnswer: boolean,
): string | undefined {
	return withoutAnswer ? undefined : asks[0]?.askId;
}

/** The composer's quiet line and its toggle; null when no open text ask is waiting for you in the thread. */
export function toReplyAnswers(
	asks: readonly ThreadTextAsk[],
	askerName: string | null,
	withoutAnswer: boolean,
): ReplyAnswersViewModel | null {
	if (asks.length === 0) {
		return null;
	}
	const named = askerName !== null && askerName !== "";
	const key = withoutAnswer
		? named
			? "chat.answers.off"
			: "chat.answers.offSomeone"
		: named
			? "chat.answers"
			: "chat.answers.someone";
	return {
		line: translate(key, { name: askerName ?? "" }),
		toggleLabel: translate(withoutAnswer ? "chat.answers.restore" : "chat.answers.skip"),
	};
}
