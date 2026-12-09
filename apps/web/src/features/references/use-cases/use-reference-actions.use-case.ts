import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";

/**
 * What the thread's Linear controls run (#643): the header's "Link a Linear issue" opens the command centre where a
 * key or URL is pasted; "Unlink" on an Overview item removes that issue. Each is one action.
 */
export function useReferenceActions(threadId: string) {
	const actions = useInjected(ActionServiceToken);
	return {
		onChooseLink: () => void actions.runById("references.chooseLink", contextOf({ threadId })),
		onUnlink: (issue: string) =>
			void actions.runById("references.unlink", contextOf({ threadId, issue })),
	};
}
