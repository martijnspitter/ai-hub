import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IConnectionsAdapter } from "../../adapters/connections.adapter";
import type { CreateConnectionInput } from "../../types/connections.types";
import {
	CreateConnectionCommand,
	connectionKindOf,
	createCreateConnectionHandler,
} from "../create-connection.command";

const unused = () => Promise.reject(new Error("unused"));
const input: CreateConnectionInput = {
	kind: "github",
	appId: "123456",
	installationId: "7890123",
	privateKey: "example-private-key-body",
	apiKey: "",
	webhookSecret: "example-webhook-secret-0123456789",
};

describe("CreateConnectionCommand handler", () => {
	it("is the remote create_connection command", () => {
		expect(withIdempotencyKey(CreateConnectionCommand(input), "k")).toMatchObject({
			type: "create_connection",
			kind: "remote",
		});
	});

	it("sends the input with the command's idempotency key and dispatches nothing: connection.created arrives on the stream", async () => {
		const sent: unknown[] = [];
		const dispatched: UnknownAction[] = [];
		const adapter: IConnectionsAdapter = {
			listConnections: unused,
			revokeConnection: unused,
			createConnection: async (payload, key) => {
				sent.push({ payload, key });
			},
		};
		await createCreateConnectionHandler(adapter)(
			withIdempotencyKey(CreateConnectionCommand(input), "k1"),
			{ dispatch: (a) => dispatched.push(a) },
		);
		expect(sent).toEqual([{ payload: input, key: "k1" }]);
		expect(dispatched).toEqual([]);
	});

	it("knows the two services", () => {
		expect(connectionKindOf("github")).toBe("github");
		expect(connectionKindOf("linear")).toBe("linear");
		expect(connectionKindOf("gitlab")).toBeNull();
		expect(connectionKindOf(undefined)).toBeNull();
	});
});
