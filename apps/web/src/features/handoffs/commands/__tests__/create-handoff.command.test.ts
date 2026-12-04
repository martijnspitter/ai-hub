import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { HandoffRequest } from "../../types/handoffs.types";
import { CreateHandoffCommand, createCreateHandoffHandler } from "../create-handoff.command";

const request: HandoffRequest = {
	agent: "bob/agent",
	threadId: "msg_1",
	what: "Add the retry column.",
	repo: "",
};

describe("CreateHandoffCommand handler", () => {
	it("is the remote create_handoff command", () => {
		expect(withIdempotencyKey(CreateHandoffCommand({ request }), "k")).toMatchObject({
			type: "create_handoff",
			kind: "remote",
		});
	});

	it("sends the request and dispatches nothing: the cards arrive on the event stream", async () => {
		const dispatched: UnknownAction[] = [];
		const sent: { request: HandoffRequest; key: string }[] = [];
		const handler = createCreateHandoffHandler({
			listAgents: () => Promise.reject(new Error("unused")),
			createHandoff: async (r, key) => {
				sent.push({ request: r, key });
			},
		});
		await handler(withIdempotencyKey(CreateHandoffCommand({ request }), "k1"), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(sent).toEqual([{ request, key: "k1" }]);
		expect(dispatched).toEqual([]);
	});
});
