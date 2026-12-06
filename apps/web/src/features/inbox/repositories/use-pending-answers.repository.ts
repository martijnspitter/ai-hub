import { useMemo } from "react";
import { useSelector } from "react-redux";
import {
	type PendingAnswer,
	type PendingAnswersRootState,
	selectPendingAnswers,
} from "../store/pending-answers.slice";

/** Every answer given and not yet answered by the hub (#292), by ask: the answer given. */
export function usePendingAnswersByAskRepository(): Readonly<Record<string, string>> {
	const pending = useSelector((state: PendingAnswersRootState) => selectPendingAnswers(state));
	return useMemo(
		() => Object.fromEntries(Object.values(pending).map((p) => [p.askId, p.answer])),
		[pending],
	);
}

/** The answers still inside their undo window, oldest first. */
export function useWaitingAnswersRepository(): readonly PendingAnswer[] {
	const pending = useSelector((state: PendingAnswersRootState) => selectPendingAnswers(state));
	return useMemo(() => Object.values(pending).filter((p) => p.status === "waiting"), [pending]);
}
