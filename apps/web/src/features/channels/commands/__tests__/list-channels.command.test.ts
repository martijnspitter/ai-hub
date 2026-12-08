import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { HubUnreachable } from "@/core/adapters/hub-api.adapter";
import type { IChannelsAdapter } from "../../adapters/channels.adapter";
import { channelsLoaded } from "../../store/snapshots";
import { createListChannelsHandler, ListChannelsCommand } from "../list-channels.command";

const unused = () => Promise.reject(new Error("not used"));

function run(listChannels: IChannelsAdapter["listChannels"]) {
	const dispatched: UnknownAction[] = [];
	const adapter: IChannelsAdapter = {
		listChannels,
		listThreads: unused,
		listSidebarThreads: unused,
		joinChannel: unused,
		createChannel: unused,
		listOlderThreads: unused,
		listArchivedThreads: unused,
		setChannelNotify: unused,
		setChannelRepo: unused,
		setThreadNotify: unused,
		reopenThread: unused,
		addReaction: unused,
		removeReaction: unused,
		getThread: unused,
	};
	const result = createListChannelsHandler(adapter)(ListChannelsCommand(), {
		dispatch: (action) => dispatched.push(action),
	});
	return { result, dispatched };
}

describe("ListChannelsCommand handler", () => {
	it("is the remote list_channels command", () => {
		expect(ListChannelsCommand()).toMatchObject({ type: "list_channels", kind: "remote" });
	});

	it("dispatches the channels exactly once", async () => {
		const channels = [{ id: "spc_dev", name: "dev", topic: "", isMember: true, memberCount: 1 }];
		const { result, dispatched } = run(async () => channels);

		await result;
		expect(dispatched).toEqual([channelsLoaded(channels)]);
	});

	it("dispatches nothing when the hub is unreachable", async () => {
		const unreachable = new HubUnreachable(new TypeError("Failed to fetch"));
		const { result, dispatched } = run(() => Promise.reject(unreachable));

		await expect(result).rejects.toBe(unreachable);
		expect(dispatched).toHaveLength(0);
	});
});
