import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";

/** The thread header's Close and Archive: each runs its action for the thread (a refusal is confirmed by the confirmation view). */
export function useThreadLifecycleButtons(threadId: string, state: string) {
	const actions = useInjected(ActionServiceToken);
	const run = (actionId: string) =>
		void actions.runById(actionId, contextOf({ threadId, threadState: state }));
	return {
		viewModel: { canClose: state === "open", canArchive: state !== "archived" },
		handlers: { onClose: () => run("thread.close"), onArchive: () => run("thread.archive") },
	};
}
