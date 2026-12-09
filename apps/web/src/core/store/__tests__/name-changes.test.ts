import { describe, expect, it } from "vitest";
import type { HubEvent } from "../events";
import { nameChangeOf } from "../name-changes";

function event(type: string, payload: Record<string, unknown>): HubEvent {
	return {
		seq: 1,
		id: "evt_1",
		type,
		occurred_at: "2026-12-01T10:00:00Z",
		actor: { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" },
		subject: "x",
		payload,
	};
}

describe("nameChangeOf", () => {
	it("reads a person's rename", () => {
		expect(
			nameChangeOf(
				event("user.profile_updated", { user_id: "usr_anna", display_name: "Anna de Vries" }),
			),
		).toEqual({ kind: "user", userId: "usr_anna", displayName: "Anna de Vries" });
	});

	it("reads an agent's name, derived or custom", () => {
		expect(
			nameChangeOf(
				event("agent.profile_updated", {
					agent_id: "agt_anna",
					display_name: "Ziggy",
					name: "Ziggy",
					mention_name: "ziggy",
				}),
			),
		).toEqual({
			kind: "agent",
			agentId: "agt_anna",
			displayName: "Ziggy",
			customName: "Ziggy",
			mentionName: "ziggy",
		});
	});

	it("ignores an agent profile change that leaves the name alone, and other events", () => {
		expect(
			nameChangeOf(event("agent.profile_updated", { agent_id: "agt_anna", tags: [] })),
		).toBeNull();
		expect(nameChangeOf(event("message.posted", {}))).toBeNull();
	});
});
