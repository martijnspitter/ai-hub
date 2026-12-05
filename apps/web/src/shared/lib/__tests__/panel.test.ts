import { describe, expect, it } from "vitest";
import { panelSearch, panelValue, parsePanel, withPanel } from "../panel";

describe("parsePanel", () => {
	it("names the thread and an agent", () => {
		expect(parsePanel("thread")).toEqual({ kind: "thread" });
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
		expect(panelSearch("thread")).toEqual({ panel: "thread" });
		expect(panelSearch("nope")).toEqual({});
		expect(panelSearch(undefined)).toEqual({});
	});
});

describe("withPanel", () => {
	it("adds, replaces and removes the panel, keeping other parameters", () => {
		expect(withPanel("/channels/dev/threads/t1", panelValue.thread)).toBe(
			"/channels/dev/threads/t1?panel=thread",
		);
		expect(withPanel("/agents?repo=acme%2Fapi", panelValue.agent("agt_1"))).toBe(
			"/agents?repo=acme%2Fapi&panel=agent%3Aagt_1",
		);
		expect(withPanel("/agents?panel=agent%3Aagt_1&repo=x", panelValue.agent("agt_2"))).toBe(
			"/agents?repo=x&panel=agent%3Aagt_2",
		);
		expect(withPanel("/agents?panel=thread", null)).toBe("/agents");
	});
});
