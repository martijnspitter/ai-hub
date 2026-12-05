import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import type { AuditEntry } from "../../types/audit.types";
import { auditPageLoaded, auditReducer } from "../audit.slice";

const entry = (id: string, type: string): AuditEntry => ({
	id,
	type,
	occurredAt: "2026-12-01T10:00:00Z",
	actor: { id: "usr_1", handle: "anna", displayName: "Anna" },
	credential: null,
	harness: null,
	subject: "user:usr_2",
	payload: {},
});

const first = (type: string | null, ...entries: AuditEntry[]) =>
	auditPageLoaded({ type, append: false, page: { entries, nextCursor: "c" } });

describe("audit slice", () => {
	it("replaces the list for a new filter and remembers every kind it saw", () => {
		let state = auditReducer(undefined, first(null, entry("a", "user.role_changed")));
		state = auditReducer(state, first("token.issued", entry("b", "token.issued")));
		expect(state.entries.map((e) => e.id)).toEqual(["b"]);
		expect(state.type).toBe("token.issued");
		expect(state.seenTypes).toEqual(["user.role_changed", "token.issued"]);
	});

	it("appends the next page of the same filter and drops a late page of another", () => {
		let state = auditReducer(undefined, first(null, entry("a", "x.y")));
		state = auditReducer(
			state,
			auditPageLoaded({
				type: null,
				append: true,
				page: { entries: [entry("b", "x.y")], nextCursor: null },
			}),
		);
		expect(state.entries.map((e) => e.id)).toEqual(["a", "b"]);
		expect(state.nextCursor).toBeNull();
		state = auditReducer(
			state,
			auditPageLoaded({
				type: "other",
				append: true,
				page: { entries: [entry("z", "other")], nextCursor: null },
			}),
		);
		expect(state.entries.map((e) => e.id)).toEqual(["a", "b"]);
	});

	it("forgets everything on sign-out", () => {
		const state = auditReducer(undefined, first(null, entry("a", "x.y")));
		expect(auditReducer(state, signedOut()).entries).toEqual([]);
	});
});
