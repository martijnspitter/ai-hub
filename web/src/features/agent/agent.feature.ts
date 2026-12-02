import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { AgentAdapterToken, createAgentAdapter } from "./adapters/agent.adapter";
import {
	createGetAgentPresenceHandler,
	GetAgentPresenceCommand,
} from "./commands/get-agent-presence.command";
import { createListRunnersHandler, ListRunnersCommand } from "./commands/list-runners.command";
import {
	createListThreadSessionsHandler,
	ListThreadSessionsCommand,
} from "./commands/list-thread-sessions.command";
import { AgentService, AgentServiceToken } from "./services/agent.service";

/** Wires the agent feature (presence, the "my agent" cockpit) into the app container and bus. */
export function registerAgentFeature(container: Container, bus: CommandBus): void {
	container
		.register(AgentAdapterToken, (c) => createAgentAdapter(c.resolve(HubApiClientToken)))
		.register(AgentServiceToken, (c) => new AgentService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(AgentAdapterToken);
	bus.register(GetAgentPresenceCommand, createGetAgentPresenceHandler(adapter));
	bus.register(ListRunnersCommand, createListRunnersHandler(adapter));
	bus.register(ListThreadSessionsCommand, createListThreadSessionsHandler(adapter));
}
