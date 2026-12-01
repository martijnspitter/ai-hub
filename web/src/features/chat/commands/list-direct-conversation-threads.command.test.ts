import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { HubApiProblem } from "@/core/adapters/hub-api.adapter";
import { spaceThreadsLoaded } from "@/features/channels";
import { fakeChatAdapter } from "../adapters/chat.adapter.fake";
import {
	createListDirectConversationThreadsHandler,
	ListDirectConversationThreadsCommand,
} from "./list-direct-conversation-threads.command";

describe("ListDirectConversationThreadsCommand handler", () => {
	const command = ListDirectConversationThreadsCommand({ conversationId: "spc_dm" });

	it("is the remote list_direct_conversation_threads command", () => {
		expect(command).toMatchObject({ type: "list_direct_conversation_threads", kind: "remote" });
	});

	it("dispatches the threads exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		await createListDirectConversationThreadsHandler(
			fakeChatAdapter({ listDirectConversationThreads: async () => [] }),
		)(command, { dispatch: (action) => dispatched.push(action) });
		expect(dispatched).toEqual([spaceThreadsLoaded([])]);
	});

	it("dispatches nothing for a conversation you can't see", async () => {
		const dispatched: UnknownAction[] = [];
		const problem = new HubApiProblem({
			type: "about:blank",
			title: "Not Found",
			status: 404,
			code: "conversation_not_found",
		});
		await expect(
			createListDirectConversationThreadsHandler(
				fakeChatAdapter({ listDirectConversationThreads: () => Promise.reject(problem) }),
			)(command, { dispatch: (action) => dispatched.push(action) }),
		).rejects.toBe(problem);
		expect(dispatched).toHaveLength(0);
	});
});
