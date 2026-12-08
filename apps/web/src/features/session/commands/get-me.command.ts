import { defineReadCommand } from "@/core/commands/read-command";
import { meRefreshed } from "@/core/store/session";
import type { ISessionAdapter } from "../adapters/session.adapter";

/** operationId `get_me`: reads you again, after the hub said what you hold is out of date (a snapshot, like the bootstrap). */
export const GetMeCommand = defineReadCommand({
	type: "get_me",
	read: (a: ISessionAdapter) => a.getMe(),
	store: meRefreshed,
});
