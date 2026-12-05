import { describe, expect, it } from "vitest";
import type { AgentActivity } from "../../types/activity.types";
import {
	formatElapsed,
	MAX_LINES,
	shuffledVerbs,
	toActivityIndicator,
	VERB_KEYS,
} from "../activity-indicator.mapper";

const base: AgentActivity = {
	agentId: "agt_anna",
	handle: "anna/agent",
	name: "Anna's agent",
	ownerName: "Anna",
	state: "queued",
	runnerOffline: false,
	askId: null,
	since: "2026-12-01T10:00:00Z",
};
const line = (over: Partial<AgentActivity>) => toActivityIndicator([{ ...base, ...over }]).lines[0];

describe("activity indicator", () => {
	it.each([
		["queued", {}, "plain", "Anna's agent will pick this up…", null],
		[
			"queued",
			{ runnerOffline: true },
			"plain",
			"Anna's agent will pick this up…",
			"Its runner is offline.",
		],
		[
			"needs_approval",
			{ askId: "ask_1" },
			"plain",
			"Waiting for Anna to let their agent respond…",
			null,
		],
		["starting", {}, "plain", "Anna's agent is starting…", null],
		["working", {}, "working", "Anna's agent is working…", null],
		["waiting", {}, "plain", "Anna's agent is waiting for an answer…", null],
		["failed", {}, "failed", "Anna's agent couldn't finish.", null],
	] as const)("%s %j is a %s line saying %j", (state, over, kind, text, note) => {
		expect(line({ state, ...over })).toMatchObject({ kind, text, note, handle: "anna/agent" });
	});

	it("names the agent when the owner isn't known", () => {
		expect(line({ state: "needs_approval", ownerName: null })?.text).toBe(
			"Waiting for Anna's agent to let their agent respond…",
		);
	});

	it("gives a working line its sentence around a verb, and the time since the turn began", () => {
		const l = line({ state: "working", since: "2026-12-01T10:00:00Z" });
		expect(l).toMatchObject({
			before: "Anna's agent is ",
			after: "…",
			since: "2026-12-01T10:00:00Z",
		});
		expect(l?.verbs).toHaveLength(VERB_KEYS.length);
	});

	it("shuffles the verbs per turn, the same way every time for the same turn", () => {
		const turn = shuffledVerbs("agt_anna:2026-12-01T10:00:00Z");
		expect(shuffledVerbs("agt_anna:2026-12-01T10:00:00Z")).toEqual(turn);
		expect([...turn].sort()).toEqual([...shuffledVerbs("another turn")].sort());
		expect(shuffledVerbs("agt_anna:2026-12-01T10:05:00Z")).not.toEqual(turn);
		expect(new Set(turn).size).toBe(VERB_KEYS.length);
	});

	it("shows at most three agents and counts the rest", () => {
		const many = ["a", "b", "c", "d", "e"].map((id) => ({ ...base, agentId: `agt_${id}` }));
		const vm = toActivityIndicator(many);
		expect(vm.lines.map((l) => l.id)).toEqual(["agt_a", "agt_b", "agt_c"]);
		expect(vm.more).toBe("+2 more");
		expect(MAX_LINES).toBe(3);
		expect(toActivityIndicator(many.slice(0, 3)).more).toBeNull();
		expect(toActivityIndicator([])).toEqual({ lines: [], more: null });
	});

	it("formats how long a turn has been going", () => {
		expect([0, 24, 59.9, 60, 65, 3725, -3].map(formatElapsed)).toEqual([
			"0s",
			"24s",
			"59s",
			"1m 00s",
			"1m 05s",
			"62m 05s",
			"0s",
		]);
	});
});
