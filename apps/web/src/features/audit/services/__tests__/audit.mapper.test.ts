import { describe, expect, it } from "vitest";
import type { AuditEntry } from "../../types/audit.types";
import { allKinds, auditEntryViewModel, kindLabel, kindOptions } from "../audit.mapper";

const entry: AuditEntry = {
	id: "evt_1",
	type: "user.role_changed",
	occurredAt: "2026-12-01T10:05:00.123456Z",
	actor: { id: "usr_1", handle: "anna", displayName: "Anna" },
	credential: "person",
	harness: null,
	subject: "user:usr_2",
	payload: { user_id: "usr_2", role: "admin", nested: { a: 1 }, none: null },
};

describe("audit mapper", () => {
	it("says who, what and when, with the details the hub sends", () => {
		expect(auditEntryViewModel(entry)).toEqual({
			id: "evt_1",
			what: "Role changed",
			kind: "user.role_changed",
			who: "Anna",
			handle: "@anna",
			when: "Dec 1, 2026, 10:05 UTC",
			dateTime: "2026-12-01T10:05:00.123456Z",
			via: "via person",
			subject: "user:usr_2",
			details: [
				{ key: "user_id", value: "usr_2" },
				{ key: "role", value: "admin" },
				{ key: "nested", value: '{"a":1}' },
				{ key: "none", value: "null" },
			],
		});
	});

	it("shows a kind it doesn't know as the hub names it", () => {
		expect(kindLabel("token.issued")).toBe("token.issued");
		expect(auditEntryViewModel({ ...entry, type: "token.issued" }).what).toBe("token.issued");
	});

	it("shortens a long value and joins the credential and harness", () => {
		const vm = auditEntryViewModel({
			...entry,
			credential: "agent",
			harness: "pi",
			payload: { body: "x".repeat(300) },
		});
		expect(vm.via).toBe("via agent · pi");
		expect(vm.details[0]?.value).toHaveLength(201);
	});

	it("offers all, the audited kinds and any other kind seen", () => {
		const options = kindOptions(["user.role_changed", "token.issued"]);
		expect(options[0]).toEqual({ value: allKinds, label: "All kinds" });
		expect(options.map((o) => o.value)).toContain("wake.grant_revoked");
		expect(options.at(-1)).toEqual({ value: "token.issued", label: "token.issued" });
		expect(options.filter((o) => o.value === "user.role_changed")).toHaveLength(1);
	});
});
