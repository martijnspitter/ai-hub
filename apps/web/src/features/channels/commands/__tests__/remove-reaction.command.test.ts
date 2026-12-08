import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IChannelsAdapter } from "../../adapters/channels.adapter";
import { createRemoveReactionHandler, RemoveReactionCommand } from "../remove-reaction.command";

const unused = () => Promise.reject(new Error("not used"));

describe("RemoveReactionCommand handler", () => {
	it("is the remote remove_reaction command", () => {
		expect(RemoveReactionCommand({ messageId: "msg_1", emoji: "👍" })).toMatchObject({
			type: "remove_reaction",
			kind: "remote",
		});
	});

	it("calls the adapter with the message, the emoji and the key and dispatches nothing", async () => {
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
			setChannelNotify: unused,
			setChannelRepo: unused,
			setThreadNotify: unused,
			addReaction: async (messageId, emoji, key) => {
				calls.push(`add:${messageId}:${emoji}:${key}`);
			},
			removeReaction: async (messageId, emoji, key) => {
				calls.push(`remove:${messageId}:${emoji}:${key}`);
			},
		};
		await createRemoveReactionHandler(adapter)(
			withIdempotencyKey(RemoveReactionCommand({ messageId: "msg_1", emoji: "👍" }), "k1"),
			{ dispatch: (action) => dispatched.push(action) },
		);

		expect(calls).toEqual(["remove:msg_1:👍:k1"]);
		expect(dispatched).toHaveLength(0);
	});
});
