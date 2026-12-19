import { describe, expect, it } from "vitest";
import { agentHandlesOf, toAddressedChips } from "../addressed.mapper";

describe("agentHandlesOf", () => {
	it("keeps the agents among the handles, normalized and once", () => {
		expect(agentHandlesOf(["bob", "@Anna/Agent", "anna/agent", " carol/agent "])).toEqual([
			"anna/agent",
			"carol/agent",
		]);
	});

	it("is empty for people only", () => {
		expect(agentHandlesOf(["bob", "carol"])).toEqual([]);
	});
});

describe("toAddressedChips", () => {
	const people = [{ handle: "anna", displayName: "Anna" }];

	it("names the chip after the agent's owner", () => {
		expect(toAddressedChips(["anna/agent"], people)).toEqual([
			{
				handle: "anna/agent",
				label: "For Anna's agent",
				removeLabel: "Remove: this message is no longer for Anna's agent",
			},
		]);
	});

	it("falls back to the owner's handle while the people are unknown", () => {
		expect(toAddressedChips(["bob/agent"], people)[0]?.label).toBe("For bob's agent");
	});

	it("has no chips without agents", () => {
		expect(toAddressedChips([], people)).toEqual([]);
	});
});
