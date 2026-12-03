import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { createWorkAdapter, WorkAdapterToken } from "./adapters/work.adapter";
import {
	createGetWorkStatusHandler,
	GetWorkStatusCommand,
} from "./commands/get-work-status.command";
import {
	createReleaseThreadSessionHandler,
	ReleaseThreadSessionCommand,
} from "./commands/release-thread-session.command";
import { WorkService, WorkServiceToken } from "./services/work.service";

/** Wires the work feature (work in progress at a glance, #176) into the app container and bus. */
export function registerWorkFeature(container: Container, bus: CommandBus): void {
	container
		.register(WorkAdapterToken, (c) => createWorkAdapter(c.resolve(HubApiClientToken)))
		.register(WorkServiceToken, (c) => new WorkService(c.resolve(CommandBusToken)));
	const adapter = container.resolve(WorkAdapterToken);
	bus.register(GetWorkStatusCommand, createGetWorkStatusHandler(adapter));
	bus.register(ReleaseThreadSessionCommand, createReleaseThreadSessionHandler(adapter));
}
