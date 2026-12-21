import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { OrgChange } from "../../types/org.types";
import { createSetOrgHandler, orgListOf, SetOrgCommand } from "../set-org.command";

describe("SetOrgCommand handler", () => {
	it("is the remote set_org command", () => {
		expect(withIdempotencyKey(SetOrgCommand({ change: {}, version: 0 }), "k")).toMatchObject({
			type: "set_org",
			kind: "remote",
		});
	});

	it("saves the change against the version and dispatches nothing: the event stream changes the settings", async () => {
		const dispatched: UnknownAction[] = [];
		const saved: { change: OrgChange; version: number; key: string }[] = [];
		const handler = createSetOrgHandler({
			getOrgName: () => Promise.reject(new Error("unused")),
			getSettings: () => Promise.reject(new Error("unused")),
			setOrg: async (change, version, key) => {
				saved.push({ change, version, key });
			},
		});
		await handler(
			withIdempotencyKey(SetOrgCommand({ change: { name: "Acme" }, version: 2 }), "k1"),
			{ dispatch: (a) => dispatched.push(a) },
		);
		expect(saved).toEqual([{ change: { name: "Acme" }, version: 2, key: "k1" }]);
		expect(dispatched).toEqual([]);
	});
});

describe("orgListOf", () => {
	it("reads a list of an action context: one value per line, nothing for an empty text", () => {
		expect(orgListOf("")).toEqual([]);
		expect(orgListOf("a.test")).toEqual(["a.test"]);
		expect(orgListOf("a.test\nb.test")).toEqual(["a.test", "b.test"]);
	});
});
