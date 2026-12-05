import { describe, expect, it } from "vitest";
import { channelNavEntries, directNavEntries, unreadMarker } from "../nav-entries.mapper";

const conversations = (count: number, unread: Record<string, number> = {}) =>
	Array.from({ length: count }, (_, index) => ({
		spaceId: `c${index + 1}`,
		unread: unread[`c${index + 1}`] ?? 0,
	}));
const ids = (entries: readonly { spaceId: string }[]) => entries.map((entry) => entry.spaceId);

describe("directNavEntries", () => {
	it("holds the ten most recent conversations, the oldest only via New", () => {
		const shown = directNavEntries(conversations(11), [], null);

		expect(shown).toHaveLength(10);
		expect(ids(shown)).not.toContain("c11");
	});
	it("shows every conversation while there are ten or fewer", () => {
		expect(ids(directNavEntries(conversations(3), [], null))).toEqual(["c1", "c2", "c3"]);
	});
	it("keeps an old unread conversation, in its place", () => {
		const shown = directNavEntries(conversations(12, { c12: 2 }), [], null);

		expect(ids(shown)).toEqual([..."1234567890".split("").map((_, i) => `c${i + 1}`), "c12"]);
	});
	it("pins a starred conversation first, even an old one", () => {
		const shown = directNavEntries(conversations(12), ["c12", "c3"], null);

		expect(ids(shown).slice(0, 3)).toEqual(["c3", "c12", "c1"]);
		expect(ids(shown)).toHaveLength(11);
	});
	it("keeps the open conversation even when it is old", () => {
		expect(ids(directNavEntries(conversations(12), [], "c11"))).toContain("c11");
	});
});

describe("channelNavEntries", () => {
	it("lists every channel as given and pins the starred ones first", () => {
		const entries = [
			{ spaceId: "a", unread: 0 },
			{ spaceId: "b", unread: 3 },
			{ spaceId: "c", unread: 0 },
		];

		expect(ids(channelNavEntries(entries, []))).toEqual(["a", "b", "c"]);
		expect(ids(channelNavEntries(entries, ["c"]))).toEqual(["c", "a", "b"]);
	});
});

describe("unreadMarker", () => {
	it("shows the count of a channel that is not muted", () => {
		expect(unreadMarker(3, false, true)).toEqual({ count: 3, dot: false });
	});
	it("shows no count for a muted channel, only a dot while something needs you", () => {
		expect(unreadMarker(3, true, false)).toEqual({ count: 0, dot: false });
		expect(unreadMarker(3, true, true)).toEqual({ count: 0, dot: true });
	});
});
