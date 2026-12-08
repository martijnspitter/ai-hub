import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { HubApiProblem } from "@/core/adapters/hub-api.adapter";
import type { IChannelsAdapter } from "../../adapters/channels.adapter";
import { threadLoaded } from "../../store/snapshots";
import type { Message, ThreadWithMessages } from "../../types/channel.types";
import { createGetThreadHandler, GetThreadCommand } from "../get-thread.command";

const unused = () => Promise.reject(new Error("not used"));

const root: Message = {
	id: "msg_1",
	threadId: "msg_1",
	channelId: "spc_dev",
	author: { type: "agent", id: "agt_anna", handle: "anna/agent", display_name: "Anna's agent" },
	body: "Starting on #26.",
	via: { harness: "pi", label: "#26 web" },
	createdAt: "2026-12-01T10:00:00Z",
	version: 1,
};

function run(getThread: IChannelsAdapter["getThread"]) {
	const dispatched: UnknownAction[] = [];
	const adapter: IChannelsAdapter = {
		listChannels: unused,
		joinChannel: unused,
		createChannel: unused,
		listThreads: unused,
		listSidebarThreads: unused,
		listOlderThreads: unused,
		listArchivedThreads: unused,
		setChannelNotify: unused,
		setChannelRepo: unused,
		setThreadNotify: unused,
		reopenThread: unused,
		addReaction: unused,
		removeReaction: unused,
		getThread,
	};
	const result = createGetThreadHandler(adapter)(GetThreadCommand({ threadId: "msg_1" }), {
		dispatch: (action) => dispatched.push(action),
	});
	return { result, dispatched };
}

describe("GetThreadCommand handler", () => {
	it("is the remote get_thread command", () => {
		expect(GetThreadCommand({ threadId: "msg_1" })).toMatchObject({
			type: "get_thread",
			kind: "remote",
		});
	});

	it("dispatches the thread and its messages exactly once", async () => {
		const loaded: ThreadWithMessages = {
			thread: {
				id: "msg_1",
				channelId: "spc_dev",
				root,
				replyCount: 0,
				lastActivityAt: root.createdAt,
				state: "open",
				nothingOpen: false,
			},
			messages: [root],
		};
		const { result, dispatched } = run(async () => loaded);

		await result;
		expect(dispatched).toEqual([threadLoaded(loaded)]);
	});

	it("dispatches nothing for a thread you can't see", async () => {
		const problem = new HubApiProblem({
			type: "about:blank",
			title: "Not Found",
			status: 404,
			code: "thread_not_found",
		});
		const { result, dispatched } = run(() => Promise.reject(problem));

		await expect(result).rejects.toBe(problem);
		expect(dispatched).toHaveLength(0);
	});
});
