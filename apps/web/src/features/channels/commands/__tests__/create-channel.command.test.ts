import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { IChannelsAdapter } from "../../adapters/channels.adapter";
import { CreateChannelCommand, createCreateChannelHandler } from "../create-channel.command";

const unused = () => Promise.reject(new Error("not used"));

describe("CreateChannelCommand handler", () => {
	it("is the remote create_channel command", () => {
		expect(CreateChannelCommand({ name: "ops", topic: "" })).toMatchObject({
			type: "create_channel",
			kind: "remote",
		});
	});

	it("creates the channel, dispatches nothing and resolves to the name the hub chose", async () => {
		const dispatched: UnknownAction[] = [];
		const created: string[][] = [];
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
			joinChannel: unused,
			createChannel: async (name, topic, key) => {
				created.push([name, topic, key]);
				return "release-notes";
			},
		};
		const result = await createCreateChannelHandler(adapter)(
			withIdempotencyKey(
				CreateChannelCommand({ name: "Release Notes", topic: "What shipped" }),
				"k1",
			),
			{ dispatch: (action) => dispatched.push(action) },
		);

		expect(result).toBe("release-notes");
		expect(created).toEqual([["Release Notes", "What shipped", "k1"]]);
		expect(dispatched).toHaveLength(0);
	});

	it("opens the channel under the name the hub gave it, when asked to", async () => {
		const opened: string[] = [];
		const adapter = { createChannel: async () => "release-notes" } as unknown as IChannelsAdapter;
		const handler = createCreateChannelHandler(adapter, (path) => opened.push(path));
		await handler(
			withIdempotencyKey(CreateChannelCommand({ name: "Release Notes", topic: "" }), "k"),
			{
				dispatch: () => {},
			},
		);
		expect(opened).toEqual([]);
		await handler(
			withIdempotencyKey(
				CreateChannelCommand({ name: "Release Notes", topic: "", open: true }),
				"k",
			),
			{ dispatch: () => {} },
		);
		expect(opened).toEqual(["/channels/release-notes"]);
	});
});
