import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { HubApiProblem } from "@/core/adapters/hub-api.adapter";
import type { IChannelsAdapter } from "../../adapters/channels.adapter";
import {
	archivedThreadsLoaded,
	channelThreadsLoaded,
	olderThreadsLoaded,
	sidebarThreadsLoaded,
} from "../../store/snapshots";
import type { ChannelWithThreads, ThreadsPage } from "../../types/channel.types";
import { createListThreadsHandler, ListThreadsCommand } from "../list-threads.command";

const unused = () => Promise.reject(new Error("not used"));

function run(
	listThreads: IChannelsAdapter["listThreads"],
	listOlderThreads: IChannelsAdapter["listOlderThreads"] = unused,
	command = ListThreadsCommand({ channel: "dev" }),
	listArchivedThreads: IChannelsAdapter["listArchivedThreads"] = unused,
	listSidebarThreads: IChannelsAdapter["listSidebarThreads"] = unused,
) {
	const dispatched: UnknownAction[] = [];
	const adapter: IChannelsAdapter = {
		listChannels: unused,
		joinChannel: unused,
		createChannel: unused,
		listThreads,
		listSidebarThreads,
		listOlderThreads,
		listArchivedThreads,
		setChannelNotify: unused,
		setChannelRepo: unused,
		setThreadNotify: unused,
		reopenThread: unused,
		addReaction: unused,
		removeReaction: unused,
		getThread: unused,
	};
	const result = createListThreadsHandler(adapter)(command, {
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
			channel: { id: "spc_dev", name: "dev", topic: "", isMember: true, memberCount: 1 },
			threads: [],
			nextCursor: "c1",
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

	it("with a cursor, loads the channel's older threads and dispatches them exactly once", async () => {
		const page: ThreadsPage = { spaceId: "spc_dev", threads: [], nextCursor: null };
		const asked: string[][] = [];
		const { result, dispatched } = run(
			unused,
			async (channel, after) => {
				asked.push([channel, after]);
				return page;
			},
			ListThreadsCommand({ channel: "spc_dev", after: "c1" }),
		);

		await result;
		expect(asked).toEqual([["spc_dev", "c1"]]);
		expect(dispatched).toEqual([olderThreadsLoaded(page)]);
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

	it("with archived, loads the channel's archived threads and dispatches them exactly once", async () => {
		const archived = [] as const;
		const { result, dispatched } = run(
			unused,
			unused,
			ListThreadsCommand({ channel: "dev", archived: true }),
			async () => archived,
		);

		await result;
		expect(dispatched).toEqual([archivedThreadsLoaded({ threads: archived })]);
	});

	it("with sidebar, loads the few threads the sidebar shows and dispatches them exactly once (#553)", async () => {
		const asked: string[] = [];
		const { result, dispatched } = run(
			unused,
			unused,
			ListThreadsCommand({ channel: "spc_dev", sidebar: true }),
			unused,
			async (channelId) => {
				asked.push(channelId);
				return { kind: "mine", threads: [] };
			},
		);

		await result;
		expect(asked).toEqual(["spc_dev"]);
		expect(dispatched).toEqual([
			sidebarThreadsLoaded({ channelId: "spc_dev", kind: "mine", threads: [] }),
		]);
	});
});
