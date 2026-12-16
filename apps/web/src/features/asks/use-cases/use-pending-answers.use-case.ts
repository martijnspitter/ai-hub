import { useEffect, useId } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { ViewScopeServiceToken } from "@/core/services/view-scope.service";
import { useWaitingAnswersRepository } from "../repositories/use-pending-answers.repository";
import { toPendingAnswerViewModel } from "../services/pending-answer.mapper";

/**
 * The toasts of answers still inside their undo window (#292): "Answered: Approve · Undo" (", with a note" when one goes with it, #734). Undo (`mod+z`, which the
 * newest answer owns) cancels the answer so it never reaches the hub; closing the toast sends it now.
 */
export function usePendingAnswers() {
	const actions = useInjected(ActionServiceToken);
	const scopes = useInjected(ViewScopeServiceToken);
	const scope = useId();
	const waiting = useWaitingAnswersRepository();
	const latest = waiting.at(-1)?.askId ?? null;

	useEffect(() => {
		void actions.publish(scope, latest === null ? [] : ["pending-answer"], {
			undoAskId: latest ?? "",
		});
	}, [actions, scope, latest]);
	useEffect(() => () => void scopes.end(scope), [scopes, scope]);

	return {
		viewModel: {
			items: waiting.map((pending) => ({
				askId: pending.askId,
				title: toPendingAnswerViewModel(pending.answer, pending.note !== undefined),
			})),
		},
		handlers: {
			onUndo: (askId: string) => void actions.runById("ask.undo", contextOf({ undoAskId: askId })),
			onClose: (askId: string) => void actions.runById("ask.sendNow", contextOf({ askId })),
		},
	};
}
