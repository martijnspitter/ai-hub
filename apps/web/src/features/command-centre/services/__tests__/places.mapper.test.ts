import { describe, expect, it } from "vitest";
import type { Actor } from "@/features/channels";
import type { ChatMe, DirectConversation } from "@/features/direct-conversations";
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
describe("toPlaces", () => {
	const places = toPlaces({
		channels: [{ id: "chn_dev", name: "dev", topic: "Building", isMember: true, memberCount: 1 }],
		conversations: [self, withBob],
		self,
		actors: { usr_anna: anna, agt_anna: annaAgent, usr_bob: bob },
		me,
	});
	const byPath = Object.fromEntries(places.map((p) => [p.path, p]));

	it("has channels, conversations (your agent's at /me), people and agents", () => {
		expect(Object.keys(byPath).sort()).toEqual(
			["/channels/dev", "/me", "/direct/dm_bob", "/agents/agt_anna"].sort(),
		);
	});

	it("has no threads: the search view lists the recent ones", () => {
		expect(places.filter((p) => p.path.includes("/threads/"))).toEqual([]);
	});

	it("gives a place its id from its path, one place per path", () => {
		expect(places.filter((p) => p.path === "/direct/dm_bob")).toHaveLength(1);
		expect(byPath["/agents/agt_anna"]?.id).toBe("place:/agents/agt_anna");
	});
});
