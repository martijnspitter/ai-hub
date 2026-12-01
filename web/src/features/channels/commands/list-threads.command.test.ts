import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { HubApiProblem } from "@/core/adapters/hub-api.adapter";
import type { IChannelsAdapter } from "../adapters/channels.adapter";
import { channelThreadsLoaded } from "../store/snapshots";
import type { ChannelWithThreads } from "../types/channel.types";
import { createListThreadsHandler, ListThreadsCommand } from "./list-threads.command";

const unused = () => Promise.reject(new Error("not used"));

function run(listThreads: IChannelsAdapter["listThreads"]) {
	const dispatched: UnknownAction[] = [];
	const adapter: IChannelsAdapter = { listChannels: unused, listThreads, getThread: unused };
	const result = createListThreadsHandler(adapter)(ListThreadsCommand({ channel: "dev" }), {
		dispatch: (action) => dispatched.push(action),
	});
	return { result, dispatched };
}

describe("ListThreadsCommand handler", () => {
	it("is the remote list_threads command", () => {
		expect(ListThreadsCommand({ channel: "dev" })).toMatchObject({
			type: "list_threads",
			kind: "remote",
		});
	});

	it("loads the channel by name and dispatches it with its threads exactly once", async () => {
		const loaded: ChannelWithThreads = {
			channel: { id: "spc_dev", name: "dev", topic: "" },
			threads: [],
		};
		const asked: string[] = [];
		const { result, dispatched } = run(async (channel) => {
			asked.push(channel);
			return loaded;
		});

		await result;
		expect(asked).toEqual(["dev"]);
		expect(dispatched).toEqual([channelThreadsLoaded(loaded)]);
	});

	it("dispatches nothing for an unknown channel", async () => {
		const problem = new HubApiProblem({
			type: "about:blank",
			title: "Not Found",
			status: 404,
			code: "channel_not_found",
		});
		const { result, dispatched } = run(() => Promise.reject(problem));

		await expect(result).rejects.toBe(problem);
		expect(dispatched).toHaveLength(0);
	});
});
