import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { useNewThreadDraftRepository } from "../repositories/use-new-thread.repository";

/** The channel header's New thread button (#769): `newThread.open`, the same as the key `C`. */
export function useNewThreadButton(channel: string) {
	const actions = useInjected(ActionServiceToken);
	const draft = useNewThreadDraftRepository(channel);
	return {
		viewModel: {
			open: draft.open,
		},
		handlers: {
			onOpen: () => void actions.runById("newThread.open", contextOf({ channelName: channel })),
		},
	};
}
