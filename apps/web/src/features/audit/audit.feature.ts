import { HubApiClientToken } from "@/core/adapters/hub-api.adapter";
import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { AuditAdapterToken, createAuditAdapter } from "./adapters/audit.adapter";
import { createListAuditLogHandler, ListAuditLogCommand } from "./commands/list-audit-log.command";
import { AuditService, AuditServiceToken } from "./services/audit.service";

/** Wires the admin audit log (Settings → Hub, #326) into the app container and bus. */
export function registerAuditFeature(container: Container, bus: CommandBus): void {
	container
		.register(AuditAdapterToken, (c) => createAuditAdapter(c.resolve(HubApiClientToken)))
		.register(AuditServiceToken, (c) => new AuditService(c.resolve(CommandBusToken)));
	bus.register(
		ListAuditLogCommand,
		createListAuditLogHandler(container.resolve(AuditAdapterToken)),
	);
}
