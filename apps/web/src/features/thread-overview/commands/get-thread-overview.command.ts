import { defineReadCommand } from "@/core/commands/read-command";
import type { IThreadOverviewAdapter } from "../adapters/thread-overview.adapter";
import { threadOverviewLoaded } from "../store/thread-overview.slice";

/** operationId `get_thread_overview`: where a thread stands now (#364). */
export const GetThreadOverviewCommand = defineReadCommand({
	type: "get_thread_overview",
	read: (
		a: IThreadOverviewAdapter,
		{ threadId, activityLimit }: { readonly threadId: string; readonly activityLimit: number },
	) => a.getThreadOverview(threadId, activityLimit),
	store: threadOverviewLoaded,
	returns: true,
});
