import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import { type CommandBus, CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { createHandoffsAdapter, HandoffsAdapterToken } from "./adapters/handoffs.adapter";
import {
	ChangeHandoffDraftCommand,
	changeHandoffDraftHandler,
} from "./commands/change-handoff-draft.command";
import {
	CreateHandoffCommand,
	createCreateHandoffHandler,
} from "./commands/create-handoff.command";
import { createListAgentsHandler, ListAgentsCommand } from "./commands/list-agents.command";
import { HandoffsService, HandoffsServiceToken } from "./services/handoffs.service";

/** Wires the handoffs feature (asking another person's agent for work from a thread) into the app container and bus. */
export function registerHandoffsFeature(container: Container, bus: CommandBus): void {
	container
		.register(HandoffsAdapterToken, (c) => createHandoffsAdapter(c.resolve(HubApiClientToken)))
		.register(HandoffsServiceToken, (c) => new HandoffsService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(HandoffsAdapterToken);
	bus.register(ListAgentsCommand, createListAgentsHandler(adapter));
	bus.register(CreateHandoffCommand, createCreateHandoffHandler(adapter));
	bus.register(ChangeHandoffDraftCommand, changeHandoffDraftHandler);
}
