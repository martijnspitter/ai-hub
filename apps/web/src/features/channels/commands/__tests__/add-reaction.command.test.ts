import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IChannelsAdapter } from "../../adapters/channels.adapter";
import { AddReactionCommand, createAddReactionHandler } from "../add-reaction.command";

const unused = () => Promise.reject(new Error("not used"));

describe("AddReactionCommand handler", () => {
	it("is the remote add_reaction command", () => {
		expect(AddReactionCommand({ messageId: "msg_1", emoji: "👍" })).toMatchObject({
			type: "add_reaction",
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
		await createAddReactionHandler(adapter)(
			withIdempotencyKey(AddReactionCommand({ messageId: "msg_1", emoji: "👍" }), "k1"),
			{ dispatch: (action) => dispatched.push(action) },
		);

		expect(calls).toEqual(["add:msg_1:👍:k1"]);
		expect(dispatched).toHaveLength(0);
	});
});
