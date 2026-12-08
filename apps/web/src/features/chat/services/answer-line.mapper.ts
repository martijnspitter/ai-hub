import type { Message } from "@/features/channels";
import { paths } from "@/shared/lib/paths";
import type { AnswerLineViewModel } from "../types/message.types";

/** The question is shown on one line, at most this many characters. */
const questionLength = 80;

/**
 * What a message that answers an ask shows about it (#387): a line "↳ answer to <question>: <label>" instead of the
 * hub's text fallback, or, for a reply that answers a text ask (#271), the person's own words with a link to the question
 * above. `threadPath` is the thread the question's card is in (the answer was posted there); without it, or for a
 * deleted question (empty `question`), there is no link. Null for a message that answers nothing.
 */
export function toAnswerLine(message: Message, threadPath: string): AnswerLineViewModel | null {
	const answers = message.answers;
	if (!answers || message.deleted) {
		return null;
	}
	const question = oneLine(answers.question);
	const byReply = answers.kind === "text" && message.body.trim() === answers.answer.trim();
	return {
		mode: byReply ? "reply" : "line",
		question,
		label: answers.answerLabel,
		note: byReply ? null : (answers.note ?? null),
		path:
			question !== "" && threadPath !== ""
				? paths.atMessage(threadPath, answers.questionMessageId)
				: "",
	};
}

function oneLine(text: string): string {
	const collapsed = text.replace(/\s+/g, " ").trim();
	return collapsed.length > questionLength
		? `${collapsed.slice(0, questionLength - 1).trimEnd()}…`
		: collapsed;
}
