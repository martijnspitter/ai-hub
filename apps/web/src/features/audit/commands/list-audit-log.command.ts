import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IAuditAdapter } from "../adapters/audit.adapter";
import { auditPageLoaded } from "../store/audit.slice";
import type { AuditPage } from "../types/audit.types";

/** operationId `list_audit_log`: a page of the admin audit log, of one kind or all; `after` continues a page. */
export const ListAuditLogCommand = defineCommand<
	{ readonly type: string | null; readonly after: string | null },
	AuditPage
>("list_audit_log", "remote");

export function createListAuditLogHandler(
	adapter: IAuditAdapter,
): CommandHandler<ReturnType<typeof ListAuditLogCommand>> {
	return async (command, { dispatch }) => {
		const { type, after } = command.payload;
		const page = await adapter.listAuditLog(type, after);
		dispatch(auditPageLoaded({ type, append: after !== null, page }));
		return page;
	};
}
