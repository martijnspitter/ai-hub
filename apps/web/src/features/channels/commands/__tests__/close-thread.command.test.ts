import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IChannelsAdapter } from "../../adapters/channels.adapter";
import { CloseThreadCommand, createCloseThreadHandler } from "../close-thread.command";

const unused = () => Promise.reject(new Error("not used"));

describe("CloseThreadCommand handler", () => {
	it("is the remote close_thread command", () => {
		expect(CloseThreadCommand({ threadId: "msg_1" })).toMatchObject({
			type: "close_thread",
			kind: "remote",
		});
	});

	it("calls the adapter with the thread and the key and dispatches nothing", async () => {
		const dispatched: UnknownAction[] = [];
		const calls: string[] = [];
		const adapter: IChannelsAdapter = {
			listChannels: unused,
			listThreads: unused,
			listOlderThreads: unused,
			listArchivedThreads: unused,
			getThread: unused,
			createChannel: unused,
			joinChannel: unused,
			reopenThread: unused,
			addReaction: unused,
			removeReaction: unused,
			setChannelNotify: unused,
			setChannelRepo: unused,
			setThreadNotify: unused,
			closeThread: async (threadId, key) => {
				calls.push(`${threadId}:${key}`);
			},
		};
		await createCloseThreadHandler(adapter)(
			withIdempotencyKey(CloseThreadCommand({ threadId: "msg_1" }), "k1"),
			{ dispatch: (action) => dispatched.push(action) },
		);

		expect(calls).toEqual(["msg_1:k1"]);
		expect(dispatched).toHaveLength(0);
	});
});
