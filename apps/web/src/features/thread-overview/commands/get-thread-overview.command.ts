import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IThreadOverviewAdapter } from "../adapters/thread-overview.adapter";
import { threadOverviewLoaded } from "../store/thread-overview.slice";
import type { ThreadOverview } from "../types/overview.types";

/** operationId `get_thread_overview`: where a thread stands now (#364). */
export const GetThreadOverviewCommand = defineCommand<
	{ readonly threadId: string; readonly activityLimit: number },
	ThreadOverview
>("get_thread_overview", "remote");

export function createGetThreadOverviewHandler(
	adapter: IThreadOverviewAdapter,
): CommandHandler<ReturnType<typeof GetThreadOverviewCommand>> {
	return async (command, { dispatch }) => {
		const overview = await adapter.getThreadOverview(
			command.payload.threadId,
			command.payload.activityLimit,
		);
		dispatch(threadOverviewLoaded(overview));
		return overview;
	};
}
