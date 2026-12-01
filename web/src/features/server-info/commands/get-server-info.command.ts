import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IServerInfoAdapter } from "../adapters/server-info.adapter";
import { serverInfoReceived } from "../store/server-info.slice";
import type { ServerInfo } from "../types/server-info.types";

/** operationId `get_server_info`. */
export const GetServerInfoCommand = defineCommand<void, ServerInfo>("get_server_info", "remote");

export function createGetServerInfoHandler(
	adapter: IServerInfoAdapter,
): CommandHandler<ReturnType<typeof GetServerInfoCommand>> {
	return async (_command, { dispatch }) => {
		const info = await adapter.getServerInfo();
		dispatch(serverInfoReceived(info));
		return info;
	};
}
