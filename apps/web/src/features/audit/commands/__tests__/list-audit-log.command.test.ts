import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { auditPageLoaded } from "../../store/audit.slice";
import type { AuditPage } from "../../types/audit.types";
import { createListAuditLogHandler, ListAuditLogCommand } from "../list-audit-log.command";

const page: AuditPage = { entries: [], nextCursor: "c2" };

describe("ListAuditLogCommand handler", () => {
	it("is the remote list_audit_log command", () => {
		expect(ListAuditLogCommand({ type: null, after: null })).toMatchObject({
			type: "list_audit_log",
			kind: "remote",
		});
	});

	it("reads a page of a kind and dispatches it once; a cursor appends", async () => {
		const calls: unknown[] = [];
		const handler = createListAuditLogHandler({
			listAuditLog: async (type, after) => {
				calls.push([type, after]);
				return page;
			},
		});
		const dispatched: UnknownAction[] = [];
		const context = { dispatch: (a: UnknownAction) => dispatched.push(a) };
		await handler(ListAuditLogCommand({ type: "user.role_changed", after: null }), context);
		await handler(ListAuditLogCommand({ type: "user.role_changed", after: "c2" }), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(calls).toEqual([
			["user.role_changed", null],
			["user.role_changed", "c2"],
		]);
		expect(dispatched).toEqual([
			auditPageLoaded({ type: "user.role_changed", append: false, page }),
			auditPageLoaded({ type: "user.role_changed", append: true, page }),
		]);
	});
});
