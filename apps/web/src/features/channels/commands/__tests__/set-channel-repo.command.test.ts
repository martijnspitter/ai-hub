import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IChannelsAdapter } from "../../adapters/channels.adapter";
import { createSetChannelRepoHandler, SetChannelRepoCommand } from "../set-channel-repo.command";

const unused = () => Promise.reject(new Error("not used"));

describe("SetChannelRepoCommand handler", () => {
	it("is the remote set_channel_repo command", () => {
		expect(SetChannelRepoCommand({ channelId: "spc_1", repo: "" })).toMatchObject({
			type: "set_channel_repo",
			kind: "remote",
		});
	});

	it("calls the adapter with the channel, repo and key and dispatches nothing", async () => {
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
			setChannelNotify: unused,
			setChannelRepo: async (id, repo, key) => {
				calls.push(`${id}:${repo}:${key}`);
			},
			setThreadNotify: unused,
		};
		await createSetChannelRepoHandler(adapter)(
			withIdempotencyKey(
				SetChannelRepoCommand({ channelId: "spc_1", repo: "github.com/acme/web-app" }),
				"k1",
			),
			{ dispatch: (action) => dispatched.push(action) },
		);

		expect(calls).toEqual(["spc_1:github.com/acme/web-app:k1"]);
		expect(dispatched).toHaveLength(0);
	});
});
