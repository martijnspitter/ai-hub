import { describe, expect, it } from "vitest";
import type { Actor, ThreadSummary } from "@/features/channels";
import type { ChatMe, DirectConversation } from "@/features/chat";
import { toPlaces } from "../places.mapper";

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
const thread = (id: string, channelId: string, body: string): ThreadSummary => ({
	id,
	channelId,
	replyCount: 0,
	lastActivityAt: "2026-12-01T10:00:00Z",
	state: "open",
	nothingOpen: false,
	root: {
		id,
		threadId: id,
		channelId,
		author: anna,
		body,
		via: null,
		createdAt: "2026-12-01T10:00:00Z",
		version: 1,
	},
});

describe("toPlaces", () => {
	const places = toPlaces({
		channels: [{ id: "chn_dev", name: "dev", topic: "Building", isMember: true, memberCount: 1 }],
		conversations: [self, withBob],
		self,
		actors: { usr_anna: anna, agt_anna: annaAgent, usr_bob: bob },
		me,
		threads: [thread("msg_1", "chn_dev", "Deploy plan"), thread("msg_2", "dm_bob", "Lunch?")],
	});
	const byPath = Object.fromEntries(places.map((p) => [p.path, p]));

	it("has channels, conversations (your agent's at /me), threads, people and agents", () => {
		expect(Object.keys(byPath).sort()).toEqual(
			[
				"/channels/dev",
				"/me",
				"/direct/dm_bob",
				"/channels/dev/threads/msg_1",
				"/direct/dm_bob/threads/msg_2",
				"/agents/agt_anna",
			].sort(),
		);
	});

	it("names a thread by its title and says where it is", () => {
		expect(byPath["/channels/dev/threads/msg_1"]).toMatchObject({
			kind: "thread",
			label: "Deploy plan",
			hint: "#dev",
		});
	});

	it("gives a place its id from its path, one place per path", () => {
		expect(places.filter((p) => p.path === "/direct/dm_bob")).toHaveLength(1);
		expect(byPath["/agents/agt_anna"]?.id).toBe("place:/agents/agt_anna");
	});
});

describe("toPlaces and archived threads (#287)", () => {
	it("leaves archived threads out of the places: they stay reachable by link and search", () => {
		const places = toPlaces({
			channels: [{ id: "chn_dev", name: "dev", topic: "", isMember: true, memberCount: 1 }],
			conversations: [self],
			self,
			actors: {},
			me,
			threads: [
				thread("msg_1", "chn_dev", "Live one"),
				{ ...thread("msg_2", "chn_dev", "Put away"), state: "archived" },
			],
		});

		expect(places.filter((p) => p.kind === "thread").map((p) => p.label)).toEqual(["Live one"]);
	});
});
