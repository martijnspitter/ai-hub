import { defineReadCommand } from "@/core/commands/read-command";
import type { IActivityAdapter } from "../adapters/activity.adapter";
import { threadActivityLoaded } from "../store/activity.slice";

/** operationId `get_thread_activity`: what agents are doing in a thread, as the hub knows it now. */
export const GetThreadActivityCommand = defineReadCommand({
	type: "get_thread_activity",
	read: (a: IActivityAdapter, { threadId }: { readonly threadId: string }) =>
		a.getThreadActivity(threadId),
	store: threadActivityLoaded,
	returns: true,
});
