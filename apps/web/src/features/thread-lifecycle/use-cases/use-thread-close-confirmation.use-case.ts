import { useEffect } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import {
	useCloseConfirmationRepository,
	useUnshownCloseConfirmationRepository,
} from "../repositories/use-close-confirmation.repository";
import {
	closeConfirmViewId,
	toCloseConfirmationViewModel,
} from "../services/close-confirmation.mapper";

/**
 * The confirmation a refused close or archive waits for (#584), for the open thread (null: none is open, a list is).
 * One that was started in the command centre is asked there, in its `thread.closeConfirm` view, once; from then on the
 * thread shows it too.
 */
export function useThreadCloseConfirmation(threadId: string | null) {
	const actions = useInjected(ActionServiceToken);
	const confirmation = useCloseConfirmationRepository(threadId ?? "");
	const unshown = useUnshownCloseConfirmationRepository();
	const unshownThread = unshown?.threadId ?? null;

	useEffect(() => {
		if (unshownThread === null) {
			return;
		}
		void actions
			.runById("commandCentre.open", contextOf({ view: closeConfirmViewId }))
			.then(() => actions.runById("thread.confirmShown", contextOf({ threadId: unshownThread })));
	}, [actions, unshownThread]);

	const model = threadId && confirmation ? toCloseConfirmationViewModel(confirmation) : null;
	const run = (actionId: string) =>
		model &&
		void actions.runById(actionId, contextOf({ threadId: model.threadId, intent: model.intent }));
	return {
		viewModel: model,
		handlers: { onConfirm: () => run("thread.confirm"), onKeepOpen: () => run("thread.keepOpen") },
	};
}
