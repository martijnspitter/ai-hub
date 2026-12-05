import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { createUsageAdapter, UsageAdapterToken } from "./adapters/usage.adapter";
import { createGetUsageHandler, GetUsageCommand } from "./commands/get-usage.command";
import { UsageService, UsageServiceToken } from "./services/usage.service";

/** Wires the usage feature (tokens and cost per session, swarm and day, #322) into the app container and bus. */
export function registerUsageFeature(container: Container, bus: CommandBus): void {
	container
		.register(UsageAdapterToken, (c) => createUsageAdapter(c.resolve(HubApiClientToken)))
		.register(UsageServiceToken, (c) => new UsageService(c.resolve(CommandBusToken)));
	bus.register(GetUsageCommand, createGetUsageHandler(container.resolve(UsageAdapterToken)));
}
