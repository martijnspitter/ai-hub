import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { meRefreshed } from "@/core/store/session";
import type { ISessionAdapter } from "../adapters/session.adapter";

/** operationId `get_me`: reads you again, after the hub said what you hold is out of date (a snapshot, like the bootstrap). */
export const GetMeCommand = defineCommand<void, void>("get_me", "remote");

export function createGetMeHandler(
	adapter: ISessionAdapter,
): CommandHandler<ReturnType<typeof GetMeCommand>> {
	return async (_command, { dispatch }) => {
		dispatch(meRefreshed(await adapter.getMe()));
	};
}
