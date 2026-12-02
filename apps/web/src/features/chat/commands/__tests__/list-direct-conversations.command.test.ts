import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { HubUnreachable } from "@/core/adapters/hub-api.adapter";
import { fakeChatAdapter } from "../../adapters/chat.adapter.fake";
import { conversationsLoaded } from "../../store/snapshots";
import type { DirectConversationSnapshot } from "../../types/chat.types";
import {
	createListDirectConversationsHandler,
	ListDirectConversationsCommand,
} from "../list-direct-conversations.command";

function run(listDirectConversations: () => Promise<DirectConversationSnapshot[]>) {
	const dispatched: UnknownAction[] = [];
	const result = createListDirectConversationsHandler(fakeChatAdapter({ listDirectConversations }))(
		ListDirectConversationsCommand(),
		{ dispatch: (action) => dispatched.push(action) },
	);
	return { result, dispatched };
}

describe("ListDirectConversationsCommand handler", () => {
	it("is the remote list_direct_conversations command", () => {
		expect(ListDirectConversationsCommand()).toMatchObject({
			type: "list_direct_conversations",
			kind: "remote",
		});
	});

	it("dispatches the conversations exactly once", async () => {
		const { result, dispatched } = run(async () => []);
		await result;
		expect(dispatched).toEqual([conversationsLoaded([])]);
	});

	it("dispatches nothing when the hub is unreachable", async () => {
		const unreachable = new HubUnreachable(new TypeError("Failed to fetch"));
		const { result, dispatched } = run(() => Promise.reject(unreachable));
		await expect(result).rejects.toBe(unreachable);
		expect(dispatched).toHaveLength(0);
	});
});
