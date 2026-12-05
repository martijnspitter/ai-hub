import { type CommandResult, withQuietFailure } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ListAuditLogCommand } from "../commands/list-audit-log.command";
import type { AuditPage } from "../types/audit.types";

export interface IAuditService {
	/** Reads a page of the audit log (the next one with `after`); a failure shows in the view, with no notice. */
	loadAuditLog(type: string | null, after: string | null): Promise<CommandResult<AuditPage>>;
}

export const AuditServiceToken = createToken<IAuditService>("AuditService");

export class AuditService implements IAuditService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadAuditLog(type: string | null, after: string | null): Promise<CommandResult<AuditPage>> {
		return this.#bus.execute(withQuietFailure(ListAuditLogCommand({ type, after })));
	}
}
