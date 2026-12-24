import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import { fakeDirectConversationsAdapter } from "../../adapters/direct-conversations.adapter.fake";
import {
	CreateDirectConversationCommand,
	createCreateDirectConversationHandler,
} from "../create-direct-conversation.command";

describe("CreateDirectConversationCommand handler", () => {
	it("is the remote create_direct_conversation command", () => {
		expect(CreateDirectConversationCommand({ handles: ["bob"] })).toMatchObject({
			type: "create_direct_conversation",
			kind: "remote",
		});
	});

	it("starts the conversation with the command's key and dispatches nothing (the event brings it)", async () => {
		const dispatched: UnknownAction[] = [];
		const calls: unknown[] = [];
		const handler = createCreateDirectConversationHandler(
			fakeDirectConversationsAdapter({
				createDirectConversation: async (handles, key) => {
					calls.push([handles, key]);
					return "spc_dm";
				},
			}),
		);

		const id = await handler(
			withIdempotencyKey(CreateDirectConversationCommand({ handles: ["bob", "bob/agent"] }), "k1"),
			{ dispatch: (action) => dispatched.push(action) },
		);

		expect(id).toBe("spc_dm");
		expect(calls).toEqual([[["bob", "bob/agent"], "k1"]]);
		expect(dispatched).toHaveLength(0);
	});
});
