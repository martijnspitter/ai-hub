import { describe, expect, it } from "vitest";
import { type KnownSpaces, starsToSend } from "../local-stars-move.mapper";

const known: KnownSpaces = {
	channels: [
		{ id: "spc_dev", name: "dev" },
		{ id: "spc_ops", name: "ops" },
	],
	conversationIds: ["spc_dm_1", "spc_dm_2"],
	starred: [],
};

describe("starsToSend", () => {
	it("sends a star for each channel (by id) and each conversation", () => {
		expect(starsToSend(["spc_dev", "spc_dm_2"], known)).toEqual([
			{ kind: "channel", spaceId: "spc_dev" },
			{ kind: "direct", spaceId: "spc_dm_2" },
		]);
	});

	it("matches a channel by name for old entries, with or without the #", () => {
		expect(starsToSend(["ops", "#dev"], known)).toEqual([
			{ kind: "channel", spaceId: "spc_ops" },
			{ kind: "channel", spaceId: "spc_dev" },
		]);
	});

	it("sends nothing for what the hub already has starred, so another browser's choices stand", () => {
		expect(
			starsToSend(["spc_dev", "spc_dm_1"], { ...known, starred: ["spc_dev", "spc_dm_1"] }),
		).toEqual([]);
	});

	it("sends a space once however it is named, and drops what matches nothing", () => {
		expect(starsToSend(["spc_dev", "dev", "spc_gone", "nope"], known)).toEqual([
			{ kind: "channel", spaceId: "spc_dev" },
		]);
	});
});
