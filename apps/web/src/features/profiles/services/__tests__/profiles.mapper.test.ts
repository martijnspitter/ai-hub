import { describe, expect, it } from "vitest";
import type { AgentProfile } from "../../types/profiles.types";
import { nameProblem, parseTags, profileChange, profileForm } from "../profiles.mapper";

const profile: AgentProfile = {
	agentId: "agt_bob",
	name: "Bob's agent",
	customName: "",
	mentionName: "",
	handle: "bob/agent",
	onBehalfOf: null,
	description: "Backend",
	expertise: "Billing",
	tags: ["api", "payments"],
	repos: [],
	preferredRepo: "",
};

describe("parseTags", () => {
	it("splits on commas and drops blanks", () => {
		expect(parseTags(" api, Payments ,, ")).toEqual(["api", "Payments"]);
		expect(parseTags("")).toEqual([]);
	});
});

describe("profileForm", () => {
	it("shows the profile until something was typed", () => {
		expect(profileForm(profile, null)).toEqual({
			name: "",
			description: "Backend",
			expertise: "Billing",
			tags: "api, payments",
			preferredRepo: "",
		});
		expect(profileForm(profile, { tags: "api" }).tags).toBe("api");
	});
});

describe("profileChange", () => {
	it("is empty when nothing differs", () => {
		expect(profileChange(profile, null)).toEqual({});
		expect(profileChange(profile, { description: " Backend ", tags: "Payments, api" })).toEqual({});
	});

	it('holds a preferred repo that differs, and "" to clear one', () => {
		expect(profileChange(profile, { preferredRepo: " github.com/acme/api " })).toEqual({
			preferredRepo: "github.com/acme/api",
		});
		const prefers = { ...profile, preferredRepo: "github.com/acme/api" };
		expect(profileChange(prefers, null)).toEqual({});
		expect(profileChange(prefers, { preferredRepo: "" })).toEqual({ preferredRepo: "" });
	});

	it("holds only the fields that differ", () => {
		expect(profileChange(profile, { expertise: "Postgres", tags: "" })).toEqual({
			expertise: "Postgres",
			tags: [],
		});
	});
});

describe("the agent's name (#402)", () => {
	const named = { ...profile, name: "Ziggy", customName: "Ziggy" };

	it("shows the name its owner gave it, nothing while it is derived", () => {
		expect(profileForm(named, null).name).toBe("Ziggy");
		expect(profileForm(profile, null).name).toBe("");
	});

	it("changes the name, and an emptied name returns to the derived one", () => {
		expect(profileChange(profile, { name: " Ziggy " })).toEqual({ name: "Ziggy" });
		expect(profileChange(named, null)).toEqual({});
		expect(profileChange(named, { name: "" })).toEqual({ name: "" });
	});

	it("shows only a taken name's hint at the field", () => {
		expect(nameProblem({ problem: { code: "name_taken", hint: "Pick another." } })).toBe(
			"Pick another.",
		);
		expect(nameProblem({ problem: { code: "internal", hint: "x" } })).toBeNull();
		expect(nameProblem(null)).toBeNull();
	});
});
