import { describe, expect, it } from "vitest";
import type { AgentProfile } from "../../types/profiles.types";
import { panelAgent, toAgentPanel, toAgentRow } from "../agent-directory.mapper";

const agent: AgentProfile = {
	agentId: "agt_bob",
	name: "Bob's agent",
	customName: "",
	mentionName: "",
	handle: "bob/agent",
	onBehalfOf: { id: "usr_bob", name: "Bob", handle: "bob" },
	description: "Payments",
	expertise: "payments",
	tags: ["payments"],
	repos: ["github.com/acme/api"],
	preferredRepo: "",
};

describe("agent directory mapper", () => {
	it("a row links the profile and the summary, which keeps the filter", () => {
		const row = toAgentRow(agent, { expertise: "", repo: "acme/api" });
		expect(row.href).toBe("/agents/agt_bob");
		expect(row.previewHref).toBe("/agents?repo=acme%2Fapi&panel=agent%3Aagt_bob");
	});

	it("the panel names an agent of the list; anything else is none", () => {
		expect(panelAgent("agent:agt_bob", [agent])).toBe(agent);
		expect(panelAgent("agent:agt_x", [agent])).toBeNull();
		expect(panelAgent("thread", [agent])).toBeNull();
		expect(panelAgent("", [agent])).toBeNull();
	});

	it("the panel closes to the directory without it", () => {
		expect(toAgentPanel(agent, "/agents").closeHref).toBe("/agents");
	});
});
