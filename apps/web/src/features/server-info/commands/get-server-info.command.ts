import { defineReadCommand } from "@/core/commands/read-command";
import type { IServerInfoAdapter } from "../adapters/server-info.adapter";
import { serverInfoReceived } from "../store/server-info.slice";

/** operationId `get_server_info`. */
export const GetServerInfoCommand = defineReadCommand({
	type: "get_server_info",
	read: (a: IServerInfoAdapter) => a.getServerInfo(),
	store: serverInfoReceived,
	returns: true,
});
