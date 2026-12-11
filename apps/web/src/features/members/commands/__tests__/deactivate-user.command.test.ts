import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IMembersAdapter } from "../../adapters/members.adapter";
import { createDeactivateUserHandler, DeactivateUserCommand } from "../deactivate-user.command";

const unused = () => Promise.reject(new Error("unused"));

describe("DeactivateUserCommand handler", () => {
	it("is the remote deactivate_user command", () => {
		expect(DeactivateUserCommand({ id: "usr_bob" })).toMatchObject({
			type: "deactivate_user",
			kind: "remote",
		});
	});

	it("makes one request with the command's idempotency key and dispatches nothing: the event brings the change", async () => {
		const sent: unknown[] = [];
		const dispatched: UnknownAction[] = [];
		const adapter: IMembersAdapter = {
			listMembers: unused,
			setUserRole: unused,
			reactivateUser: unused,
			deactivateUser: async (id, key) => void sent.push([id, key]),
		};
		await createDeactivateUserHandler(adapter)(
			withIdempotencyKey(DeactivateUserCommand({ id: "usr_bob" }), "k1"),
			{
				dispatch: (a) => dispatched.push(a),
			},
		);
		expect(sent).toEqual([["usr_bob", "k1"]]);
		expect(dispatched).toEqual([]);
	});
});
