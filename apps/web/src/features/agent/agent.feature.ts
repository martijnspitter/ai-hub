import { createClipboardAdapter } from "@/core/adapters/clipboard.adapter";
import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { AgentAdapterToken, createAgentAdapter } from "./adapters/agent.adapter";
import {
	CopySessionTailCommand,
	createCopySessionTailHandler,
} from "./commands/copy-session-tail.command";
import {
	createGetAgentPresenceHandler,
	GetAgentPresenceCommand,
} from "./commands/get-agent-presence.command";
import { createListRunnersHandler, ListRunnersCommand } from "./commands/list-runners.command";
import {
	createListThreadSessionsHandler,
	ListThreadSessionsCommand,
} from "./commands/list-thread-sessions.command";
import {
	createListWakeGrantsHandler,
	ListWakeGrantsCommand,
} from "./commands/list-wake-grants.command";
import {
	createRevokeWakeGrantHandler,
	RevokeWakeGrantCommand,
} from "./commands/revoke-wake-grant.command";
import { AgentService, AgentServiceToken } from "./services/agent.service";

/** Wires the agent feature (presence, the "my agent" cockpit, thread grants) into the app container and bus. */
export function registerAgentFeature(container: Container, bus: CommandBus): void {
	container
		.register(AgentAdapterToken, (c) => createAgentAdapter(c.resolve(HubApiClientToken)))
		.register(AgentServiceToken, (c) => new AgentService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(AgentAdapterToken);
	bus.register(GetAgentPresenceCommand, createGetAgentPresenceHandler(adapter));
	bus.register(ListRunnersCommand, createListRunnersHandler(adapter));
	bus.register(ListThreadSessionsCommand, createListThreadSessionsHandler(adapter));
	bus.register(ListWakeGrantsCommand, createListWakeGrantsHandler(adapter));
	bus.register(CopySessionTailCommand, createCopySessionTailHandler(createClipboardAdapter()));
	bus.register(RevokeWakeGrantCommand, createRevokeWakeGrantHandler(adapter));
}
