import { describe, expect, it } from "vitest";
import { panelSearch, panelValue, parsePanel, withPanel } from "../panel";

describe("parsePanel", () => {
	it("names the Overview (and its old name) and an agent", () => {
		expect(parsePanel("overview")).toEqual({ kind: "overview" });
		expect(parsePanel("thread")).toEqual({ kind: "overview" });
		expect(parsePanel("agent:agt_1")).toEqual({ kind: "agent", agentId: "agt_1" });
	});

	it("ignores anything else", () => {
		for (const value of [undefined, null, 3, "", "agent:", "task:1", "Thread", "nope"]) {
			expect(parsePanel(value)).toBeNull();
		}
	});
});

describe("panelSearch", () => {
	it("keeps a known panel and leaves an unknown one out", () => {
		expect(panelSearch("overview")).toEqual({ panel: "overview" });
		expect(panelSearch("thread")).toEqual({ panel: "overview" });
		expect(panelSearch("nope")).toEqual({});
		expect(panelSearch(undefined)).toEqual({});
	});
});

describe("withPanel", () => {
	it("adds, replaces and removes the panel, keeping other parameters", () => {
		expect(withPanel("/channels/dev/threads/t1", panelValue.overview)).toBe(
			"/channels/dev/threads/t1?panel=overview",
		);
		expect(withPanel("/agents?repo=acme%2Fapi", panelValue.agent("agt_1"))).toBe(
			"/agents?repo=acme%2Fapi&panel=agent%3Aagt_1",
		);
		expect(withPanel("/agents?panel=agent%3Aagt_1&repo=x", panelValue.agent("agt_2"))).toBe(
			"/agents?repo=x&panel=agent%3Aagt_2",
		);
		expect(withPanel("/agents?panel=overview", null)).toBe("/agents");
	});
});
