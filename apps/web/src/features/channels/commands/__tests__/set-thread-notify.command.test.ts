import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IChannelsAdapter } from "../../adapters/channels.adapter";
import { createSetThreadNotifyHandler, SetThreadNotifyCommand } from "../set-thread-notify.command";

const unused = () => Promise.reject(new Error("not used"));

describe("SetThreadNotifyCommand handler", () => {
	it("is the remote set_thread_notify command", () => {
		expect(SetThreadNotifyCommand({ threadId: "x_1", mode: "muted" })).toMatchObject({
			type: "set_thread_notify",
			kind: "remote",
		});
	});

	it("calls the adapter with the target, mode and key and dispatches nothing", async () => {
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
			reopenThread: unused,
			addReaction: unused,
			removeReaction: unused,
			setChannelRepo: unused,
			setChannelNotify: async (id, mode, key) => {
				calls.push(`${id}:${mode}:${key}`);
			},
			setThreadNotify: async (id, mode, key) => {
				calls.push(`${id}:${mode}:${key}`);
			},
		};
		await createSetThreadNotifyHandler(adapter)(
			withIdempotencyKey(SetThreadNotifyCommand({ threadId: "x_1", mode: "following" }), "k1"),
			{ dispatch: (action) => dispatched.push(action) },
		);

		expect(calls).toEqual(["x_1:following:k1"]);
		expect(dispatched).toHaveLength(0);
	});
});
