import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { useServiceConnectedRepository } from "@/core/repositories/use-service-connected.repository";
import { ActionServiceToken } from "@/core/services/action.service";

/**
 * What the thread's Linear controls run (#643): the header's "Link a Linear issue" opens the command centre where a
 * key or URL is pasted; "Unlink" on an Overview item removes that issue. Each is one action, and each is offered only
 * while the org has connected Linear (`linearConnected`, ADR-0037 decision 15).
 */
export function useReferenceActions(threadId: string) {
	const actions = useInjected(ActionServiceToken);
	const linearConnected = useServiceConnectedRepository("linear");
	const published = linearConnected ? { linearConnected: "true" } : {};
	return {
		linearConnected,
		onChooseLink: () =>
			void actions.runById("references.chooseLink", contextOf({ threadId, ...published })),
		onUnlink: (issue: string) =>
			void actions.runById("references.unlink", contextOf({ threadId, issue, ...published })),
	};
}
