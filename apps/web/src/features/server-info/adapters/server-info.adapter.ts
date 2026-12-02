import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { ServerInfo } from "../types/server-info.types";

export interface IServerInfoAdapter {
	getServerInfo(): Promise<ServerInfo>;
}

export const ServerInfoAdapterToken = createToken<IServerInfoAdapter>("ServerInfoAdapter");

export function createServerInfoAdapter(client: HubApiClient): IServerInfoAdapter {
	return {
		getServerInfo: () => unwrap(client.GET("/info")),
	};
}
