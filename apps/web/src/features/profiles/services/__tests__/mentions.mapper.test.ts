import { describe, expect, it } from "vitest";
import type { AgentProfile } from "../../types/profiles.types";
import { agentLabel, mentionResolver, toMentionableAgents } from "../mentions.mapper";
import { mentionLine } from "../profiles.mapper";

const alfred: AgentProfile = {
	agentId: "agt_martijn",
	name: "Alfred",
	customName: "Alfred",
	mentionName: "alfred",
	handle: "martijn/agent",
	onBehalfOf: { id: "usr_martijn", name: "Martijn", handle: "martijn" },
	description: "",
	expertise: "",
	tags: [],
	repos: [],
	preferredRepo: "",
};
const annas: AgentProfile = {
	...alfred,
	agentId: "agt_anna",
	name: "Anna's agent",
	customName: "",
	mentionName: "",
	handle: "anna/agent",
	onBehalfOf: { id: "usr_anna", name: "Anna", handle: "anna" },
};
const service: AgentProfile = {
	...alfred,
	agentId: "agt_ci",
	name: "CI",
	customName: "CI",
	mentionName: "ci",
	handle: "ci",
	onBehalfOf: null,
};

describe("toMentionableAgents", () => {
	it("keeps the agents that act for a person, with their mention name and owner", () => {
		expect(toMentionableAgents([alfred, annas, service])).toEqual([
			{
				id: "agt_martijn",
				handle: "martijn/agent",
				mentionName: "alfred",
				name: "Alfred",
				named: true,
				ownerHandle: "martijn",
				ownerName: "Martijn",
			},
			{
				id: "agt_anna",
				handle: "anna/agent",
				mentionName: "",
				name: "Anna's agent",
				named: false,
				ownerHandle: "anna",
				ownerName: "Anna",
			},
		]);
	});
});

describe("agentLabel", () => {
	it("says whose agent a named one is, and leaves the derived name as it is", () => {
		const [a, b] = toMentionableAgents([alfred, annas]);
		expect(a && agentLabel(a)).toBe("Alfred · Martijn's agent");
		expect(b && agentLabel(b)).toBe("Anna's agent");
	});
});

describe("mentionResolver", () => {
	const resolve = mentionResolver(toMentionableAgents([alfred, annas]));

	it("names the same agent by its handle and by its mention name", () => {
		const byHandle = resolve("martijn/agent");
		expect(byHandle).toEqual({ byline: "· Martijn", title: "Alfred · Martijn's agent" });
		expect(resolve("alfred")).toEqual(byHandle);
		expect(resolve("Alfred")).toEqual(byHandle);
		expect(resolve("anna/agent")).toEqual({ byline: "· Anna", title: "Anna's agent" });
	});

	it("names nobody it doesn't know, and no person", () => {
		expect(resolve("zed")).toBeNull();
		expect(resolve("martijn")).toBeNull();
	});

	it("leaves a mention name two agents share, or a person's handle, unresolved", () => {
		const other = { ...annas, name: "Alfred", customName: "Alfred", mentionName: "alfred" };
		expect(mentionResolver(toMentionableAgents([alfred, other]))("alfred")).toBeNull();
		const clash = { ...alfred, mentionName: "anna" };
		expect(mentionResolver(toMentionableAgents([clash, annas]))("anna")).toBeNull();
	});
});

describe("mentionLine", () => {
	it("is there with a mention name and absent without", () => {
		expect(mentionLine(alfred)).toBe("Mention it as @alfred");
		expect(mentionLine(annas)).toBeNull();
	});
});
