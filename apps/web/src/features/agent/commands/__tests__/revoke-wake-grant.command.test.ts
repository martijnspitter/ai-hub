import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { createRevokeWakeGrantHandler, RevokeWakeGrantCommand } from "../revoke-wake-grant.command";

describe("RevokeWakeGrantCommand handler", () => {
	it("is the remote revoke_wake_grant command", () => {
		expect(RevokeWakeGrantCommand({ grantId: "wgr_1" })).toMatchObject({
			type: "revoke_wake_grant",
			kind: "remote",
		});
	});

	it("revokes the grant and dispatches nothing: the event stream removes it", async () => {
		const dispatched: UnknownAction[] = [];
		const revoked: string[] = [];
		const handler = createRevokeWakeGrantHandler({
			getAgentPresence: () => Promise.reject(new Error("unused")),
			setRunnerKeepAwake: async () => {},
			openSessionView: async () => {},
			listRunners: async () => [],
			listThreadSessions: async () => [],
			listWakeGrants: async () => [],
			revokeWakeGrant: async (id) => {
				revoked.push(id);
			},
		});
		await handler(RevokeWakeGrantCommand({ grantId: "wgr_1" }), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(revoked).toEqual(["wgr_1"]);
		expect(dispatched).toEqual([]);
	});
});
