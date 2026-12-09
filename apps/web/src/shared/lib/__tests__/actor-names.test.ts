import { describe, expect, it } from "vitest";
import { derivedAgentName, renamedActor } from "../actor-names";

const anna = { id: "usr_anna", display_name: "Anna" };
const agent = { id: "agt_anna", display_name: "Anna's agent", on_behalf_of: anna };

describe("derivedAgentName", () => {
	it("follows the hub's rule: 's agent, or ' agent after an s", () => {
		expect(derivedAgentName("Anna")).toBe("Anna's agent");
		expect(derivedAgentName("Chris")).toBe("Chris' agent");
	});
});

describe("renamedActor", () => {
	it("renames the person", () => {
		expect(
			renamedActor(anna, { kind: "user", userId: "usr_anna", displayName: "Anna de Vries" }),
		).toEqual({
			id: "usr_anna",
			display_name: "Anna de Vries",
		});
	});

	it("renames the owner inside their agent and follows with a derived agent name", () => {
		expect(renamedActor(agent, { kind: "user", userId: "usr_anna", displayName: "Chris" })).toEqual(
			{
				id: "agt_anna",
				display_name: "Chris' agent",
				on_behalf_of: { id: "usr_anna", display_name: "Chris" },
			},
		);
	});

	it("leaves an agent its owner named with its name", () => {
		const ziggy = { ...agent, display_name: "Ziggy" };
		expect(renamedActor(ziggy, { kind: "user", userId: "usr_anna", displayName: "Chris" })).toEqual(
			{
				...ziggy,
				on_behalf_of: { id: "usr_anna", display_name: "Chris" },
			},
		);
	});

	it("renames an agent by its event, keeping who it acts for", () => {
		expect(
			renamedActor(agent, {
				kind: "agent",
				agentId: "agt_anna",
				displayName: "Ziggy",
				customName: "Ziggy",
				mentionName: "ziggy",
			}),
		).toEqual({
			...agent,
			display_name: "Ziggy",
		});
	});

	it("returns the same object when nothing changes", () => {
		expect(renamedActor(anna, { kind: "user", userId: "usr_bob", displayName: "Bob" })).toBe(anna);
		expect(renamedActor(anna, { kind: "user", userId: "usr_anna", displayName: "Anna" })).toBe(
			anna,
		);
		expect(
			renamedActor(agent, {
				kind: "agent",
				agentId: "agt_bob",
				displayName: "Z",
				customName: "",
				mentionName: "",
			}),
		).toBe(agent);
	});
});
