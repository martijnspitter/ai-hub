import { describe, expect, it } from "vitest";
import type { BridgeStatus } from "./bridge.ts";
import { statusLine, statusReport } from "./status.ts";
import { annaAgentMe } from "./test-fixtures.ts";

const off: BridgeStatus = {
	state: "off",
	server: undefined,
	me: undefined,
	delivered: 0,
	problem: undefined,
	retryInMs: undefined,
};

describe("statusLine", () => {
	it("clears the indicator when off and summarises otherwise", () => {
		expect(statusLine(off)).toBeUndefined();
		expect(statusLine({ ...off, state: "listening", me: annaAgentMe, delivered: 2 })).toBe(
			"hub: on (@anna/agent, 2 delivered)",
		);
		expect(statusLine({ ...off, state: "no_agent_token" })).toBe(
			"hub: needs an agent token (/hub status)",
		);
	});
});

describe("statusReport", () => {
	it("shows server, identity, count and the current problem", () => {
		const report = statusReport(
			{
				...off,
				state: "unreachable",
				server: "http://hub.test",
				me: annaAgentMe,
				delivered: 3,
				problem: "cannot reach hub at http://hub.test: connection refused",
				retryInMs: 8000,
			},
			"http://ignored.test",
		);
		expect(report).toBe(
			[
				"Hub bridge: on, but the hub is unreachable",
				"Server: http://hub.test",
				"Acting as: Anna's agent (@anna/agent), owner Anna (@anna)",
				"Delivered: 3",
				"Problem: cannot reach hub at http://hub.test: connection refused (retrying in 8s)",
			].join("\n"),
		);
	});

	it("says how to turn it on when off", () => {
		expect(statusReport(off, "http://127.0.0.1:8080")).toBe(
			[
				"Hub bridge: off",
				"Server: http://127.0.0.1:8080",
				"Delivered: 0",
				"Turn it on with /hub on, or start pi with HUB_BRIDGE=1.",
			].join("\n"),
		);
	});
});
