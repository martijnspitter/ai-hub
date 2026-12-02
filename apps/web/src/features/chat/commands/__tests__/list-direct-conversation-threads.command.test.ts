import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { HubApiProblem } from "@/core/adapters/hub-api.adapter";
import { olderThreadsLoaded, spaceThreadsLoaded, type ThreadsPage } from "@/features/channels";
import { fakeChatAdapter } from "../../adapters/chat.adapter.fake";
import {
	createListDirectConversationThreadsHandler,
	ListDirectConversationThreadsCommand,
} from "../list-direct-conversation-threads.command";

describe("ListDirectConversationThreadsCommand handler", () => {
	const command = ListDirectConversationThreadsCommand({ conversationId: "spc_dm" });

	it("is the remote list_direct_conversation_threads command", () => {
		expect(command).toMatchObject({ type: "list_direct_conversation_threads", kind: "remote" });
	});

	const page: ThreadsPage = { spaceId: "spc_dm", threads: [], nextCursor: "c2" };

	it("dispatches the latest threads exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const asked: Array<string | undefined> = [];
		await createListDirectConversationThreadsHandler(
			fakeChatAdapter({
				listDirectConversationThreads: async (_id, after) => {
					asked.push(after);
					return page;
				},
			}),
		)(command, { dispatch: (action) => dispatched.push(action) });
		expect(asked).toEqual([undefined]);
		expect(dispatched).toEqual([spaceThreadsLoaded(page)]);
	});

	it("with a cursor, dispatches the page of older threads exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const asked: Array<string | undefined> = [];
		await createListDirectConversationThreadsHandler(
			fakeChatAdapter({
				listDirectConversationThreads: async (_id, after) => {
					asked.push(after);
					return page;
				},
			}),
		)(ListDirectConversationThreadsCommand({ conversationId: "spc_dm", after: "c1" }), {
			dispatch: (action) => dispatched.push(action),
		});
		expect(asked).toEqual(["c1"]);
		expect(dispatched).toEqual([olderThreadsLoaded(page)]);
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
