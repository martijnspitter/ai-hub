import { EventStreamAdapterToken } from "@/core/adapters/event-stream.adapter";
import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { createSessionAdapter, SessionAdapterToken } from "./adapters/session.adapter";
import {
	CreateDevSessionCommand,
	createCreateDevSessionHandler,
} from "./commands/create-dev-session.command";
import {
	createDeleteSessionHandler,
	DeleteSessionCommand,
} from "./commands/delete-session.command";
import { createGetBootstrapHandler, GetBootstrapCommand } from "./commands/get-bootstrap.command";
import { SessionService, SessionServiceToken } from "./services/session.service";

/** Wires the feature's adapter, service and command handlers into the app container and bus. */
export function registerSessionFeature(container: Container, bus: CommandBus): void {
	container
		.register(SessionAdapterToken, (c) => createSessionAdapter(c.resolve(HubApiClientToken)))
		.register(SessionServiceToken, (c) => new SessionService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(SessionAdapterToken);
	const eventStream = container.resolve(EventStreamAdapterToken);
	bus
		.register(GetBootstrapCommand, createGetBootstrapHandler(adapter, eventStream))
		.register(CreateDevSessionCommand, createCreateDevSessionHandler(adapter))
		.register(DeleteSessionCommand, createDeleteSessionHandler(adapter, eventStream));
}
