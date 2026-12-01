import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { createServerInfoAdapter, ServerInfoAdapterToken } from "./adapters/server-info.adapter";
import {
	createGetServerInfoHandler,
	GetServerInfoCommand,
} from "./commands/get-server-info.command";
import { ServerInfoService, ServerInfoServiceToken } from "./services/server-info.service";

/** Wires the feature's adapter, service and command handlers into the app container and bus. */
export function registerServerInfoFeature(container: Container, bus: CommandBus): void {
	container
		.register(ServerInfoAdapterToken, (c) => createServerInfoAdapter(c.resolve(HubApiClientToken)))
		.register(ServerInfoServiceToken, (c) => new ServerInfoService(c.resolve(CommandBusToken)));
	bus.register(
		GetServerInfoCommand,
		createGetServerInfoHandler(container.resolve(ServerInfoAdapterToken)),
	);
}
