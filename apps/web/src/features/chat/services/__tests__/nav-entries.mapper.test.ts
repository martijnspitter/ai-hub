import { describe, expect, it } from "vitest";
import { visibleNavEntries } from "../nav-entries.mapper";

const entries = [
	{ spaceId: "a", unread: 0 },
	{ spaceId: "b", unread: 2 },
	{ spaceId: "c", unread: 0 },
	{ spaceId: "d", unread: 0 },
];

describe("visibleNavEntries", () => {
	it("shows nothing when nothing is starred, unread or open", () => {
		expect(visibleNavEntries([{ spaceId: "a", unread: 0 }], [], null)).toEqual([]);
	});
	it("shows starred and unread, starred first", () => {
		expect(visibleNavEntries(entries, ["d"], null).map((e) => e.spaceId)).toEqual(["d", "b"]);
	});
	it("keeps the open space even when it is neither", () => {
		expect(visibleNavEntries(entries, [], "c").map((e) => e.spaceId)).toEqual(["b", "c"]);
	});
	it("keeps the given order within each group", () => {
		expect(visibleNavEntries(entries, ["c", "a"], null).map((e) => e.spaceId)).toEqual([
			"a",
			"c",
			"b",
		]);
	});
});
