import { type TranslationKey, translate } from "@/core/i18n/translate";

/** How the fixed answers of approve and wake asks read; a choice's options are shown as they are. */
const answerLabels: Record<string, TranslationKey> = {
	approve: "asks.answer.approve",
	approve_talk: "asks.answer.approveTalk",
	approve_thread: "asks.answer.approveThread",
	deny: "asks.answer.deny",
};

/** The copy of a fixed answer (`approve`, `deny`…); undefined for a choice's own option. */
export function answerLabelKey(answer: string): TranslationKey | undefined {
	return answerLabels[answer];
}

/**
 * An answer in words for the toast that offers Undo (#292): the fixed answers read as on the buttons, and whether a
 * note goes with it (#734), so a note that was lost or wrong can still be undone.
 */
export function toPendingAnswerViewModel(answer: string, withNote: boolean): string {
	const key = answerLabelKey(answer);
	return translate(withNote ? "pendingAnswer.titleWithNote" : "pendingAnswer.title", {
		answer: key ? translate(key) : answer,
	});
}
