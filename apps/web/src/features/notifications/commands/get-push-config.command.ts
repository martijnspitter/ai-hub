import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IPushBrowserAdapter } from "../adapters/push-browser.adapter";
import type { IPushHubAdapter } from "../adapters/push-hub.adapter";
import { pushStateRead } from "../store/push.slice";

/** operationId `get_push_config`: whether the hub sends Web Push, read together with what this browser can do for `userId`. */
export const GetPushConfigCommand = defineCommand<{ readonly userId: string }, void>(
	"get_push_config",
	"remote",
);

export function createGetPushConfigHandler(
	hub: IPushHubAdapter,
	browser: IPushBrowserAdapter,
): CommandHandler<ReturnType<typeof GetPushConfigCommand>> {
	return async (command, { dispatch }) => {
		const config = await hub.getConfig();
		dispatch(pushStateRead({ ...config, ...(await browser.state(command.payload.userId)) }));
	};
}
