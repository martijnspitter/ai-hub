import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IConnectionsAdapter } from "../../adapters/connections.adapter";
import {
	createRevokeConnectionHandler,
	RevokeConnectionCommand,
} from "../revoke-connection.command";

const unused = () => Promise.reject(new Error("unused"));

describe("RevokeConnectionCommand handler", () => {
	it("is the remote revoke_connection command", () => {
		expect(withIdempotencyKey(RevokeConnectionCommand({ id: "con_gh" }), "k")).toMatchObject({
			type: "revoke_connection",
			kind: "remote",
		});
	});

	it("sends the id with the command's idempotency key and dispatches nothing: connection.revoked arrives on the stream", async () => {
		const sent: unknown[] = [];
		const dispatched: UnknownAction[] = [];
		const adapter: IConnectionsAdapter = {
			listConnections: unused,
			createConnection: unused,
			revokeConnection: async (id, key) => {
				sent.push({ id, key });
			},
		};
		await createRevokeConnectionHandler(adapter)(
			withIdempotencyKey(RevokeConnectionCommand({ id: "con_gh" }), "k2"),
			{ dispatch: (a) => dispatched.push(a) },
		);
		expect(sent).toEqual([{ id: "con_gh", key: "k2" }]);
		expect(dispatched).toEqual([]);
	});
});
