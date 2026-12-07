import { describe, expect, it } from "vitest";
import type { Actor } from "../../types/chat.types";
import { initialsOf, toAuthorViewModel, unitCount, unitOf } from "../author.mapper";

const anna: Actor = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna de Vries" };
const annasAgent: Actor = {
	type: "agent",
	id: "agt_anna",
	handle: "anna/agent",
	display_name: "Anna de Vries' agent",
	on_behalf_of: anna,
};
const bob: Actor = { type: "user", id: "usr_bob", handle: "bob", display_name: "Bob" };
const bobsAgent: Actor = {
	type: "agent",
	id: "agt_bob",
	handle: "bob/agent",
	display_name: "Bob's agent",
	on_behalf_of: bob,
};
const reviewer: Actor = {
	type: "agent",
	id: "agt_rev",
	handle: "reviewer",
	display_name: "Reviewer",
};
const hub: Actor = { type: "system", id: "sys_hub", handle: "hub", display_name: "Hub" };

const summary = (actor: Actor) => {
	const { kind, name, handle, onBehalfOf, initials, shape, isAgent, unit, label } =
		toAuthorViewModel(actor, anna.id);
	return { kind, name, handle, onBehalfOf, initials, shape, isAgent, unit, label };
};

describe("author voice (#398)", () => {
	it("tints people (me included), quiets every agent and leaves the hub neutral", () => {
		const voice = (actor: Actor) => toAuthorViewModel(actor, anna.id).voice;
		expect(voice(anna)).toBe("person");
		expect(voice(bob)).toBe("person");
		expect(voice(annasAgent)).toBe("agent");
		expect(voice(bobsAgent)).toBe("agent");
		expect(voice(reviewer)).toBe("agent");
		expect(voice(hub)).toBe("hub");
	});

	it("never leaves the distinction to colour: an agent always has a hexagon and a badge flag", () => {
		for (const actor of [annasAgent, bobsAgent, reviewer]) {
			const author = toAuthorViewModel(actor, anna.id);
			expect(author.shape).toBe("hexagon");
			expect(author.isAgent).toBe(true);
		}
	});
});

describe("toAuthorViewModel (#160)", () => {
	it("tells me, my agent, another person and their agent apart, plus the hub", () => {
		expect(summary(anna)).toEqual({
			kind: "me",
			name: "You",
			handle: "@anna",
			onBehalfOf: null,
			initials: "AD",
			shape: "round",
			isAgent: false,
			unit: unitOf(anna.id),
			label: "You",
		});
		expect(summary(annasAgent)).toEqual({
			kind: "myAgent",
			name: "Your agent",
			handle: "@anna/agent",
			onBehalfOf: null,
			initials: null,
			shape: "hexagon",
			isAgent: true,
			unit: unitOf(anna.id),
			label: "Your agent",
		});
		// An agent you named (#402) shows its name, never alone: with "on behalf of you".
		expect(summary({ ...annasAgent, display_name: "Ziggy" })).toMatchObject({
			kind: "myAgent",
			name: "Ziggy",
			onBehalfOf: "on behalf of you",
			label: "Ziggy · on behalf of you",
		});
		expect(summary(bob)).toEqual({
			kind: "person",
			name: "Bob",
			handle: "@bob",
			onBehalfOf: null,
			initials: "B",
			shape: "round",
			isAgent: false,
			unit: unitOf(bob.id),
			label: "Bob",
		});
		expect(summary(bobsAgent)).toEqual({
			kind: "agent",
			name: "Bob's agent",
			handle: "@bob/agent",
			onBehalfOf: "on behalf of Bob",
			initials: null,
			shape: "hexagon",
			isAgent: true,
			unit: unitOf(bob.id),
			label: "Bob's agent · on behalf of Bob",
		});
		expect(summary(hub)).toMatchObject({
			kind: "system",
			name: "Hub",
			initials: null,
			shape: "square",
			isAgent: false,
			unit: "system",
		});
	});

	it("gives a service agent (acting for nobody) its own colour and no owner", () => {
		expect(summary(reviewer)).toMatchObject({
			kind: "agent",
			onBehalfOf: null,
			shape: "hexagon",
			unit: unitOf(reviewer.id),
			label: "Reviewer",
		});
	});

	it("knows nobody as me when nobody is signed in", () => {
		expect(toAuthorViewModel(anna, null).kind).toBe("person");
		expect(toAuthorViewModel(annasAgent, null).kind).toBe("agent");
	});
});

describe("unitOf", () => {
	it("derives a stable colour from the id, spread over the palette", () => {
		expect(unitOf("usr_anna")).toBe(unitOf("usr_anna"));
		const units = new Set(
			Array.from({ length: 200 }, (_, i) => unitOf(`usr_01m8x${i.toString(36)}`)),
		);
		expect(units.size).toBe(unitCount);
		for (const unit of units) {
			expect(Number(unit)).toBeGreaterThanOrEqual(1);
			expect(Number(unit)).toBeLessThanOrEqual(unitCount);
		}
	});
});

describe("initialsOf", () => {
	it("takes the first letters of up to two words", () => {
		expect(initialsOf("anna de vries")).toBe("AD");
		expect(initialsOf("  Bob ")).toBe("B");
		expect(initialsOf("Émile")).toBe("É");
	});
});
