import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IChannelsAdapter } from "../../adapters/channels.adapter";
import { createJoinChannelHandler, JoinChannelCommand } from "../join-channel.command";

const unused = () => Promise.reject(new Error("not used"));

describe("JoinChannelCommand handler", () => {
	it("is the remote join_channel command", () => {
		expect(JoinChannelCommand({ channel: "dev" })).toMatchObject({
			type: "join_channel",
			kind: "remote",
		});
	});

	it("joins by name, dispatches nothing and resolves to the name", async () => {
		const dispatched: UnknownAction[] = [];
		const joined: string[] = [];
		const adapter: IChannelsAdapter = {
			listChannels: unused,
			listThreads: unused,
			listOlderThreads: unused,
			listArchivedThreads: unused,
			setChannelNotify: unused,
			setChannelRepo: unused,
			setThreadNotify: unused,
			closeThread: unused,
			reopenThread: unused,
			addReaction: unused,
			removeReaction: unused,
			getThread: unused,
			createChannel: unused,
			joinChannel: async (channel, key) => {
				joined.push(`${channel}:${key}`);
				return channel;
			},
		};
		const result = await createJoinChannelHandler(adapter)(
			withIdempotencyKey(JoinChannelCommand({ channel: "dev" }), "k1"),
			{
				dispatch: (action) => dispatched.push(action),
			},
		);

		expect(result).toBe("dev");
		expect(joined).toEqual(["dev:k1"]);
		expect(dispatched).toHaveLength(0);
	});

	it("opens the channel when asked to, and only then", async () => {
		const opened: string[] = [];
		const adapter = {
			joinChannel: async (channel: string) => channel,
		} as unknown as IChannelsAdapter;
		const handler = createJoinChannelHandler(adapter, (path) => opened.push(path));
		await handler(withIdempotencyKey(JoinChannelCommand({ channel: "dev" }), "k"), {
			dispatch: () => {},
		});
		expect(opened).toEqual([]);
		await handler(withIdempotencyKey(JoinChannelCommand({ channel: "dev", open: true }), "k"), {
			dispatch: () => {},
		});
		expect(opened).toEqual(["/channels/dev"]);
	});
});
