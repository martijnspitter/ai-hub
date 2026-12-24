import { translate } from "@/core/i18n/translate";
import { maxMessageLength, messageExcess } from "@/shared/lib/message-length";

/** What the composer says about a text the hub would refuse for its length. */
export interface TooLongViewModel {
	/** Which limit it is over and what to do: the same while you type, so a screen reader says it once. */
	readonly line: string;
	/** How far over it is, which changes with every key. */
	readonly over: string;
}

/** The most characters of a reply that answers a text ask (`answer_too_long`): less than a message holds. */
const maxAnswerLength = 4_000;

const count = new Intl.NumberFormat("en-US");

/** Null while the text can be sent. `answering`: the reply would be the answer to an open text ask (#271). */
export function toTooLong(text: string, answering: boolean): TooLongViewModel | null {
	const limit = answering ? maxAnswerLength : maxMessageLength;
	const excess = messageExcess(text, limit);
	return excess === 0
		? null
		: {
				line: translate(answering ? "chat.tooLong.answer" : "chat.tooLong", {
					limit: count.format(limit),
				}),
				over: translate("chat.tooLong.over", { count: count.format(excess) }),
			};
}
