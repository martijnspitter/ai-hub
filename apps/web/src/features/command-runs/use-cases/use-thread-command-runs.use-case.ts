import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import {
	useCatalogRepository,
	useInvocationsRepository,
	useMyUserIdRepository,
} from "@/features/extensions";
import { useThreadMessagesRepository } from "../repositories/use-command-runs.repository";
import { toPendingRuns } from "../services/runs.mapper";

/**
 * The runs in a thread of commands that declare an output and have no result yet (#752): each as the result card's frame,
 * queued, running or failed, where the invocation line is. Live from the `command.*` events.
 */
export function useThreadCommandRuns(threadId: string) {
	const invocations = useInvocationsRepository();
	const messages = useThreadMessagesRepository(threadId);
	const me = useMyUserIdRepository();
	const catalog = useCatalogRepository();
	const actions = useInjected(ActionServiceToken);
	return {
		viewModel: { runs: toPendingRuns(invocations, messages, threadId, me, catalog) },
		handlers: {
			onRunAgain: (data: Readonly<Record<string, string>>) =>
				void actions.runById("extensions.run", contextOf(data)),
		},
	};
}
