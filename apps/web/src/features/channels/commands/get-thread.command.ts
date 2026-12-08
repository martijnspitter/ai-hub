import { defineReadCommand } from "@/core/commands/read-command";
import type { IChannelsAdapter } from "../adapters/channels.adapter";
import { threadLoaded } from "../store/snapshots";

/** operationId `get_thread`: seeds a thread view; `message.posted` keeps it live. */
export const GetThreadCommand = defineReadCommand({
	type: "get_thread",
	read: (a: IChannelsAdapter, { threadId }: { threadId: string }) => a.getThread(threadId),
	store: threadLoaded,
});
