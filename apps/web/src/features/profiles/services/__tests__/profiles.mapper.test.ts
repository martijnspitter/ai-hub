import { describe, expect, it } from "vitest";
import type { AgentProfile } from "../../types/profiles.types";
import { parseTags, profileChange, profileForm } from "../profiles.mapper";

const profile: AgentProfile = {
	agentId: "agt_bob",
	name: "Bob's agent",
	handle: "bob/agent",
	onBehalfOf: null,
	description: "Backend",
	expertise: "Billing",
	tags: ["api", "payments"],
	repos: [],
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
			description: "Backend",
			expertise: "Billing",
			tags: "api, payments",
		});
		expect(profileForm(profile, { tags: "api" }).tags).toBe("api");
	});
});

describe("profileChange", () => {
	it("is empty when nothing differs", () => {
		expect(profileChange(profile, null)).toEqual({});
		expect(profileChange(profile, { description: " Backend ", tags: "Payments, api" })).toEqual({});
	});

	it("holds only the fields that differ", () => {
		expect(profileChange(profile, { expertise: "Postgres", tags: "" })).toEqual({
			expertise: "Postgres",
			tags: [],
		});
	});
});
