import { describe, expect, it } from "vitest";
import type { Channel } from "@/features/channels";
import { channelNameFrom, channelPickerRows } from "../channel-picker.mapper";

const channel = (name: string, isMember: boolean, topic = ""): Channel => ({
	id: `spc_${name}`,
	name,
	topic,
	isMember,
	memberCount: 3,
});
const channels = [
	channel("dev", true),
	channel("ops", false, "Running the hub"),
	channel("random", false),
];

describe("channelNameFrom", () => {
	it("normalises like the hub: lowercase letters, digits and dashes", () => {
		expect(channelNameFrom("  #Release Notes! ")).toBe("release-notes");
		expect(channelNameFrom("--a__b--")).toBe("a-b");
		expect(channelNameFrom("###")).toBe("");
	});
});

describe("channelPickerRows", () => {
	it("lists the channels you are not in, never the ones you are", () => {
		expect(channelPickerRows(channels, "").map((row) => row.id)).toEqual([
			"join:ops",
			"join:random",
		]);
	});
	it("searches names and topics", () => {
		const joinable = (query: string) =>
			channelPickerRows(channels, query)
				.filter((row) => row.kind === "join")
				.map((row) => row.name);

		expect(joinable("hub")).toEqual(["ops"]);
		expect(joinable("#RAND")).toEqual(["random"]);
	});
	it("offers to create a channel nobody has made", () => {
		const rows = channelPickerRows(channels, "Release Notes");

		expect(rows).toEqual([
			expect.objectContaining({ id: "create", kind: "create", name: "release-notes" }),
		]);
	});
	it("does not offer to create a channel that exists, joined or not", () => {
		expect(channelPickerRows(channels, "dev").map((row) => row.kind)).not.toContain("create");
		expect(channelPickerRows(channels, "ops").map((row) => row.kind)).toEqual(["join"]);
	});
});
