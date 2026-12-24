import { describe, expect, it } from "vitest";
import type { Actor } from "@/features/channels";
import type { ChatMe, DirectConversation } from "@/features/direct-conversations";
import {
	directWhereAgents,
	directWhereAll,
	directWherePeople,
	existingConversationId,
	toDirectDetailMessages,
	toDirectViewData,
} from "../direct-view.mapper";

const actor = (id: string, handle: string, type: "user" | "agent" = "user"): Actor => ({
	type,
	id,
	handle,
	display_name: handle,
});
const anna = actor("usr_anna", "anna");
const annaAgent = actor("agt_anna", "anna/agent", "agent");
const bob = actor("usr_bob", "bob");
const bobAgent = actor("agt_bob", "bob/agent", "agent");
const me: ChatMe = { actor: anna, user: anna, agent: annaAgent };
const people = [
	{ id: "usr_anna", handle: "anna", displayName: "Anna" },
	{ id: "usr_bob", handle: "bob", displayName: "Bob" },
	{ id: "usr_carla", handle: "carla", displayName: "Carla" },
];
const withBob: DirectConversation = {
	id: "spc_bob",
	participantIds: ["usr_anna", "usr_bob"],
	createdAt: "2026-12-01T10:00:00Z",
	lastActivityAt: null,
};
const actors = Object.fromEntries([anna, annaAgent, bob, bobAgent].map((a) => [a.id, a]));
const data = (where: string, state: "loading" | "ready" | "failed" = "ready") =>
	toDirectViewData({
		people,
		me,
		conversations: [withBob],
		actors,
		selfId: "spc_self",
		where,
		state,
	});
const ids = (where: string) => data(where).items.map((item) => item.id);

describe("toDirectViewData", () => {
	it("lists the people but not you, and every agent, yours included", () => {
		expect(ids(directWhereAll)).toEqual(["anna/agent", "bob", "bob/agent", "carla", "carla/agent"]);
	});
	it("the accessory narrows to people or to agents", () => {
		expect(ids(directWherePeople)).toEqual(["bob", "carla"]);
		expect(ids(directWhereAgents)).toEqual(["anna/agent", "bob/agent", "carla/agent"]);
	});
	it("offers the three options, everything first", () => {
		expect(data(directWhereAll).options?.map((option) => option.id)).toEqual([
			directWhereAll,
			directWherePeople,
			directWhereAgents,
		]);
	});
	it("hints the handle, and for an agent whose it is", () => {
		const items = data(directWhereAll).items;
		expect(items.find((item) => item.id === "bob")?.hint).toBe("@bob");
		expect(items.find((item) => item.id === "bob/agent")?.hint).toBe("@bob/agent · Agent of Bob");
	});
	it("↵ starts the conversation with the handle and opens it; your own agent's is My agent", () => {
		const items = data(directWhereAll).items;
		expect(items.find((item) => item.id === "bob")?.actions.primary).toMatchObject({
			actionId: "conversation.start",
			data: { handles: "bob", open: "true" },
		});
		expect(items.find((item) => item.id === "anna/agent")?.actions.primary).toMatchObject({
			actionId: "nav.open",
			data: { path: "/me" },
		});
	});
	it("carries the conversation you have for the detail pane, none for a stranger", () => {
		const items = data(directWhereAll).items;
		expect(items.find((item) => item.id === "bob")?.detail?.conversationId).toBe("spc_bob");
		expect(items.find((item) => item.id === "carla")?.detail?.conversationId).toBe("");
		expect(items.find((item) => item.id === "anna/agent")?.detail?.conversationId).toBe("spc_self");
	});
	it("offers the profile of an agent whose id is known", () => {
		const items = data(directWhereAll).items;
		expect(items.find((item) => item.id === "bob")?.actions.more).toEqual([
			{
				actionId: "nav.open",
				data: { path: "/agents/agt_bob" },
				label: "actions.conversation.openProfile",
			},
		]);
		expect(items.find((item) => item.id === "carla")?.actions.more).toBeUndefined();
	});
	it("says loading or failed while there is nobody yet", () => {
		const nobody = (state: "loading" | "failed") =>
			toDirectViewData({
				people: [],
				me,
				conversations: [],
				actors,
				selfId: null,
				where: "all",
				state,
			});
		expect(nobody("loading").state).toBe("loading");
		expect(nobody("failed").state).toBe("failed");
	});
});

describe("existingConversationId", () => {
	it("is the conversation with exactly you and them", () => {
		expect(existingConversationId("bob", [withBob], actors, me)).toBe("spc_bob");
		expect(existingConversationId("BOB", [withBob], actors, me)).toBe("spc_bob");
		expect(existingConversationId("bob/agent", [withBob], actors, me)).toBeNull();
	});
	it("is not a group", () => {
		const group = { ...withBob, participantIds: ["usr_anna", "usr_bob", "agt_bob"] };
		expect(existingConversationId("bob", [group], actors, me)).toBeNull();
	});
});

describe("toDirectDetailMessages", () => {
	const message = (id: string, deleted = false) =>
		({
			id,
			author: bob,
			body: `text ${id}`,
			createdAt: id,
			...(deleted ? { deleted: { at: "x", by: bob } } : {}),
		}) as never;
	it("keeps the last three, oldest first, and leaves deleted ones out", () => {
		expect(
			toDirectDetailMessages([
				message("1"),
				message("2"),
				message("3", true),
				message("4"),
				message("5"),
			]).map((m) => m.id),
		).toEqual(["2", "4", "5"]);
	});
});
