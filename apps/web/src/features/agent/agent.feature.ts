import { defineCommandView } from "@/core/actions/command-view";
import { createClipboardAdapter } from "@/core/adapters/clipboard.adapter";
import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { defineFeature } from "@/core/di/feature";
import { grantActions } from "./actions/grant.action";
import { runnerActions } from "./actions/runner.action";
import { sessionTailActions } from "./actions/session-tail.action";
import { AgentAdapterToken, createAgentAdapter } from "./adapters/agent.adapter";
import {
	CopySessionTailCommand,
	createCopySessionTailHandler,
} from "./commands/copy-session-tail.command";
import { GetAgentPresenceCommand } from "./commands/get-agent-presence.command";
import { ListRunnersCommand } from "./commands/list-runners.command";
import { ListThreadSessionsCommand } from "./commands/list-thread-sessions.command";
import { ListWakeGrantsCommand } from "./commands/list-wake-grants.command";
import {
	createOpenSessionViewHandler,
	OpenSessionViewCommand,
} from "./commands/open-session-view.command";
import {
	createRevokeWakeGrantHandler,
	RevokeWakeGrantCommand,
} from "./commands/revoke-wake-grant.command";
import {
	createSetRunnerSettingsHandler,
	SetRunnerSettingsCommand,
} from "./commands/set-runner-settings.command";
import { AgentService, AgentServiceToken } from "./services/agent.service";
import { agentReducer } from "./store/agent.slice";
import { agentEventTypes } from "./store/agent-events";
import { useGrantsCommandView } from "./use-cases/use-grants-command-view.use-case";
import { GrantDetailView } from "./views/grant-detail.view";

/**
 * "Revoke a grant…" as a view of the command centre (#450): your active thread grants. `↵` revokes at once (a grant can
 * be made again, so no confirmation), `⌘K` opens the thread.
 */
const grantsCommandView = defineCommandView({
	id: "agent.grants",
	resumable: true,
	title: "commandCentre.view.grants",
	placeholder: "agent.grantView.placeholder",
	source: "local",
	Detail: GrantDetailView,
	states: {
		empty: "agent.grantView.empty",
		loading: "agent.grantView.loading",
		failed: "agent.grantView.failed",
	},
	useItems: useGrantsCommandView,
});

/** Wires the agent feature (presence, the "my agent" cockpit, thread grants) into the app container and bus. */
function registerAgentFeature(container: Container, bus: CommandBus): void {
	container
		.register(AgentAdapterToken, (c) => createAgentAdapter(c.resolve(HubApiClientToken)))
		.register(AgentServiceToken, (c) => new AgentService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(AgentAdapterToken);
	bus.register(GetAgentPresenceCommand, GetAgentPresenceCommand.handler(adapter));
	bus.register(ListRunnersCommand, ListRunnersCommand.handler(adapter));
	bus.register(ListThreadSessionsCommand, ListThreadSessionsCommand.handler(adapter));
	bus.register(ListWakeGrantsCommand, ListWakeGrantsCommand.handler(adapter));
	bus.register(CopySessionTailCommand, createCopySessionTailHandler(createClipboardAdapter()));
	bus.register(
		OpenSessionViewCommand,
		createOpenSessionViewHandler(adapter, createClipboardAdapter()),
	);
	bus.register(RevokeWakeGrantCommand, createRevokeWakeGrantHandler(adapter));
	bus.register(SetRunnerSettingsCommand, createSetRunnerSettingsHandler(adapter));
}

/** The feature, as `app/features.ts` lists it. */
export const agentFeature = defineFeature({
	name: "agent",
	reducers: { agent: agentReducer },
	eventTypes: agentEventTypes,
	actions: [...grantActions, ...runnerActions, ...sessionTailActions],
	commandViews: [grantsCommandView],
	register: ({ container, bus }) => registerAgentFeature(container, bus),
});
