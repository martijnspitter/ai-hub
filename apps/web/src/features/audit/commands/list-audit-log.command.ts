import { defineReadCommand } from "@/core/commands/read-command";
import type { IAuditAdapter } from "../adapters/audit.adapter";
import { auditPageLoaded } from "../store/audit.slice";

/** operationId `list_audit_log`: a page of the admin audit log, of one kind or all; `after` continues a page. */
export const ListAuditLogCommand = defineReadCommand({
	type: "list_audit_log",
	read: (
		a: IAuditAdapter,
		{ type, after }: { readonly type: string | null; readonly after: string | null },
	) => a.listAuditLog(type, after),
	store: (page, { type, after }) => auditPageLoaded({ type, append: after !== null, page }),
	returns: true,
});
