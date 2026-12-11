import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IMembersAdapter } from "../../adapters/members.adapter";
import { createSetUserRoleHandler, SetUserRoleCommand } from "../set-user-role.command";

const unused = () => Promise.reject(new Error("unused"));

describe("SetUserRoleCommand handler", () => {
	it("is the remote set_user_role command", () => {
		expect(SetUserRoleCommand({ id: "usr_bob", role: "admin" })).toMatchObject({
			type: "set_user_role",
			kind: "remote",
		});
	});

	it("makes one request with the command's idempotency key and dispatches nothing: the event brings the change", async () => {
		const sent: unknown[] = [];
		const dispatched: UnknownAction[] = [];
		const adapter: IMembersAdapter = {
			listMembers: unused,
			deactivateUser: unused,
			reactivateUser: unused,
			setUserRole: async (id, role, key) => void sent.push(["role", id, role, key]),
		};
		await createSetUserRoleHandler(adapter)(
			withIdempotencyKey(SetUserRoleCommand({ id: "usr_bob", role: "admin" }), "k1"),
			{
				dispatch: (a) => dispatched.push(a),
			},
		);
		expect(sent).toEqual([["role", "usr_bob", "admin", "k1"]]);
		expect(dispatched).toEqual([]);
	});
});
