import { describe, expect, it } from "vitest";
import type { Actor, ThreadSummary } from "@/features/channels";
import type { ChatMe, DirectConversation } from "@/features/direct-conversations";
import { maxRecentThreads, toRecentThreadItems } from "../search.mapper";

const actor = (type: Actor["type"], id: string, handle: string, name: string): Actor => ({
	type,
	id,
	handle,
	display_name: name,
});
const anna = actor("user", "usr_anna", "anna", "Anna");
const annaAgent = actor("agent", "agt_anna", "anna/agent", "Anna's agent");
const bob = actor("user", "usr_bob", "bob", "Bob");
const me: ChatMe = { actor: anna, user: anna, agent: annaAgent };
const conversation = (id: string, participantIds: string[]): DirectConversation => ({
	id,
	participantIds,
	createdAt: "2026-12-01T10:00:00Z",
	lastActivityAt: null,
});
const self = conversation("dm_self", ["usr_anna", "agt_anna"]);
const withBob = conversation("dm_bob", ["usr_anna", "usr_bob"]);
const thread = (
	id: string,
	channelId: string,
	body: string,
	lastActivityAt: string,
	state: ThreadSummary["state"] = "open",
): ThreadSummary => ({
	id,
	channelId,
	replyCount: 0,
	lastActivityAt,
	state,
	nothingOpen: false,
	root: {
		id,
		threadId: id,
		channelId,
		author: anna,
		body,
		via: null,
		createdAt: lastActivityAt,
		version: 1,
	},
});
const base = {
	channels: [{ id: "chn_dev", name: "dev", topic: "", isMember: true, memberCount: 1 }],
	conversations: [self, withBob],
	self,
	actors: { usr_anna: anna, agt_anna: annaAgent, usr_bob: bob },
	me,
	origin: "http://hub.test",
};

describe("toRecentThreadItems", () => {
	it("lists the newest activity first, hinted with the space", () => {
		const items = toRecentThreadItems({
			...base,
			threads: [
				thread("msg_old", "chn_dev", "Older", "2026-12-01T09:00:00Z"),
				thread("msg_new", "dm_bob", "Lunch?", "2026-12-01T11:00:00Z"),
				thread("msg_mid", "dm_self", "Note to self", "2026-12-01T10:00:00Z"),
			],
		});
		expect(items.map((item) => item.id)).toEqual(["msg_new", "msg_mid", "msg_old"]);
		expect(items[0]?.hint).toContain("Bob");
		expect(items[2]?.hint).toContain("#dev");
		expect(items.map((item) => item.actions.primary.data.path)).toEqual([
			"/direct/dm_bob/threads/msg_new",
			"/me/threads/msg_mid",
			"/channels/dev/threads/msg_old",
		]);
	});

	it("opens in the panel with ⌘↵ and copies the link from ⌘K", () => {
		const [item] = toRecentThreadItems({
			...base,
			threads: [thread("msg_1", "chn_dev", "Plan", "2026-12-01T09:00:00Z")],
		});
		expect(item?.actions.secondary).toMatchObject({
			actionId: "search.openResultInPanel",
			stays: true,
			data: { path: "/channels/dev/threads/msg_1?panel=overview" },
		});
		expect(item?.actions.more?.[0]).toMatchObject({
			actionId: "search.copyLink",
			data: { text: "http://hub.test/channels/dev/threads/msg_1" },
		});
	});

	it("leaves out archived threads, threads of unknown spaces and untitled ones", () => {
		const items = toRecentThreadItems({
			...base,
			threads: [
				thread("msg_a", "chn_dev", "Archived", "2026-12-01T09:00:00Z", "archived"),
				thread("msg_b", "chn_other", "Elsewhere", "2026-12-01T09:00:00Z"),
				thread("msg_c", "chn_dev", "Closed ones stay", "2026-12-01T09:00:00Z", "closed"),
			],
		});
		expect(items.map((item) => item.id)).toEqual(["msg_c"]);
	});

	it("stops at the limit", () => {
		const threads = Array.from({ length: maxRecentThreads + 5 }, (_, index) =>
			thread(
				`msg_${index}`,
				"chn_dev",
				`Thread ${index}`,
				`2026-12-01T10:${String(index).padStart(2, "0")}:00Z`,
			),
		);
		expect(toRecentThreadItems({ ...base, threads })).toHaveLength(maxRecentThreads);
	});

	it("adds what the quiet read found, once, with the app's own threads winning", () => {
		const found = (id: string, title: string, at: string) => ({
			threadId: id,
			space: { id: "chn_dev", kind: "channel", name: "dev" },
			title,
			state: "open",
			lastActivityAt: at,
			replyCount: 0,
			matchCount: 0,
			messageId: id,
			snippet: "",
		});
		const items = toRecentThreadItems({
			...base,
			threads: [thread("msg_1", "chn_dev", "Known", "2026-12-01T09:00:00Z")],
			found: [
				found("msg_1", "Known (again)", "2026-12-01T09:00:00Z"),
				found("msg_2", "Fresh", "2026-12-01T12:00:00Z"),
			],
		});
		expect(items.map((item) => [item.id, item.label])).toEqual([
			["msg_2", "Fresh"],
			["msg_1", "Known"],
		]);
		expect(items[0]?.actions.primary.data.path).toBe("/channels/dev/threads/msg_2");
	});
});
