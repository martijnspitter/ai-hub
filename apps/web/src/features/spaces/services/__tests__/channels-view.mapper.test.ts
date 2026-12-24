import { describe, expect, it } from "vitest";
import type { Channel, Message } from "@/features/channels";
import { fuzzyScore } from "@/shared/lib/fuzzy";
import {
	channelNameFrom,
	channelsWhereAll,
	channelsWhereJoined,
	channelsWhereNotJoined,
	toChannelDetailMessages,
	toChannelsViewData,
} from "../channels-view.mapper";

const channel = (
	name: string,
	isMember: boolean,
	topic = "",
	notify?: Channel["notify"],
): Channel => ({
	id: `spc_${name}`,
	name,
	topic,
	isMember,
	memberCount: 3,
	...(notify ? { notify } : {}),
});
const channels = [
	channel("dev", true, "Building the hub", "muted"),
	channel("ops", false, "Running the hub"),
	channel("random", false),
];
const view = (
	query: string,
	where = channelsWhereAll,
	state: "loading" | "ready" | "failed" = "ready",
) => toChannelsViewData({ channels, query, where, state });
const byId = (query: string, id: string, where = channelsWhereAll) =>
	view(query, where).items.find((item) => item.id === id);

describe("channelNameFrom", () => {
	it("normalises like the hub: lowercase letters, digits and dashes", () => {
		expect(channelNameFrom("  #Release Notes! ")).toBe("release-notes");
		expect(channelNameFrom("--a__b--")).toBe("a-b");
		expect(channelNameFrom("###")).toBe("");
	});
});

describe("toChannelsViewData", () => {
	it("lists every channel with its topic as the hint, and offers all three options", () => {
		const data = view("");
		expect(data.items.map((item) => item.id)).toEqual(["dev", "ops", "random"]);
		expect(data.items[0]).toMatchObject({ label: "#dev", hint: "Building the hub" });
		expect(data.items[2]?.hint).toBe("3 members · Not joined");
		expect(data.options?.map((option) => option.id)).toEqual([
			channelsWhereAll,
			channelsWhereJoined,
			channelsWhereNotJoined,
		]);
	});

	it("narrows to the channels you are in, or the ones you are not", () => {
		expect(view("", channelsWhereJoined).items.map((item) => item.id)).toEqual(["dev"]);
		expect(view("", channelsWhereNotJoined).items.map((item) => item.id)).toEqual([
			"ops",
			"random",
		]);
	});

	it("↵ opens a channel you are in, with mute and follow in the action panel", () => {
		const item = byId("", "dev");
		expect(item?.actions.primary).toMatchObject({
			actionId: "nav.open",
			data: { path: "/channels/dev" },
		});
		expect(item?.actions.secondary).toBeUndefined();
		expect(item?.actions.more?.map((action) => action.actionId)).toEqual([
			"channel.toggleMute",
			"channel.toggleFollow",
		]);
		expect(item?.actions.more?.[0]?.data).toEqual({ channelId: "spc_dev", channelNotify: "muted" });
	});

	it("↵ joins and opens a channel you are not in; ⌘↵ only joins and the command centre stays", () => {
		const item = byId("", "ops");
		expect(item?.actions.primary).toMatchObject({
			actionId: "channel.join",
			data: { channel: "ops", open: "true" },
		});
		expect(item?.actions.secondary).toMatchObject({
			actionId: "channel.join",
			data: { channel: "ops" },
			stays: true,
		});
		expect(item?.actions.more).toBeUndefined();
	});

	it("adds “Create #name” when nothing matches, running channel.create with the typed name", () => {
		const items = view("Release Notes").items;
		expect(items.at(-1)).toMatchObject({
			id: "create",
			label: "Create #release-notes",
			actions: {
				primary: { actionId: "channel.create", data: { name: "release-notes", open: "true" } },
			},
		});
	});

	it("keeps that row for the command centre's own filter, and nothing else: only it matches the typed text", () => {
		const matching = view("Release Notes").items.filter(
			(item) =>
				fuzzyScore("Release Notes", item.label) !== null ||
				fuzzyScore("Release Notes", item.hint ?? "") !== null,
		);
		expect(matching.map((item) => item.id)).toEqual(["create"]);
	});

	it("offers no create row while something matches, for an existing name, or for text with no name", () => {
		expect(view("dev").items.map((item) => item.id)).not.toContain("create");
		expect(view("run").items.map((item) => item.id)).not.toContain("create");
		expect(view("###").items.map((item) => item.id)).not.toContain("create");
		expect(view("dev", channelsWhereNotJoined).items.map((item) => item.id)).not.toContain(
			"create",
		);
	});

	it("says loading or failed while there is nothing to list yet", () => {
		expect(
			toChannelsViewData({ channels: [], query: "", where: "all", state: "loading" }).state,
		).toBe("loading");
		expect(
			toChannelsViewData({ channels: [], query: "", where: "all", state: "failed" }).state,
		).toBe("failed");
	});
});

describe("toChannelDetailMessages", () => {
	const root = (
		id: string,
		deleted = false,
	): Pick<Message, "id" | "author" | "body" | "deleted"> => ({
		id,
		author: { type: "user" as const, id: "usr_a", handle: "a", display_name: "Anna" },
		body: `text ${id}`,
		...(deleted
			? {
					deleted: {
						at: "2026-12-01T10:00:00Z",
						by: { type: "user" as const, id: "usr_a", handle: "a", display_name: "Anna" },
					},
				}
			: {}),
	});
	it("shows the three latest roots, skipping deleted ones, in the order given", () => {
		const shown = toChannelDetailMessages([
			root("1"),
			root("2", true),
			root("3"),
			root("4"),
			root("5"),
		]);
		expect(shown.map((message) => message.id)).toEqual(["1", "3", "4"]);
		expect(shown[0]).toEqual({ id: "1", author: "Anna", text: "text 1" });
	});
});
