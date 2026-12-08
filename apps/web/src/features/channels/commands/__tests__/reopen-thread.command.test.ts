import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IChannelsAdapter } from "../../adapters/channels.adapter";
import { createReopenThreadHandler, ReopenThreadCommand } from "../reopen-thread.command";

const unused = () => Promise.reject(new Error("not used"));

describe("ReopenThreadCommand handler", () => {
	it("is the remote reopen_thread command", () => {
		expect(ReopenThreadCommand({ threadId: "msg_1" })).toMatchObject({
			type: "reopen_thread",
			kind: "remote",
		});
	});

	it("calls the adapter with the thread and the key and dispatches nothing", async () => {
		const dispatched: UnknownAction[] = [];
		const calls: string[] = [];
		const adapter: IChannelsAdapter = {
			listChannels: unused,
			listThreads: unused,
			listSidebarThreads: unused,
			listOlderThreads: unused,
			listArchivedThreads: unused,
			getThread: unused,
			createChannel: unused,
			joinChannel: unused,
			setChannelNotify: unused,
			setChannelRepo: unused,
			setThreadNotify: unused,
			addReaction: unused,
			removeReaction: unused,
			reopenThread: async (threadId, key) => {
				calls.push(`${threadId}:${key}`);
			},
		};
		await createReopenThreadHandler(adapter)(
			withIdempotencyKey(ReopenThreadCommand({ threadId: "msg_1" }), "k1"),
			{ dispatch: (action) => dispatched.push(action) },
		);

		expect(calls).toEqual(["msg_1:k1"]);
		expect(dispatched).toHaveLength(0);
	});
});
