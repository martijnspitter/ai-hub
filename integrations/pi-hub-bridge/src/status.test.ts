import { describe, expect, it } from "vitest";
import type { BridgeStatus } from "./bridge.ts";
import { type SessionScope, statusLine, statusReport } from "./status.ts";
import { annaAgentMe } from "./test-fixtures.ts";

const off: BridgeStatus = {
	state: "off",
	server: undefined,
	me: undefined,
	delivered: 0,
	problem: undefined,
	retryInMs: undefined,
};

const own: SessionScope = { mode: "own", threads: [], waiting: undefined };

describe("statusLine", () => {
	it("clears the indicator when off and summarises otherwise", () => {
		const listening: BridgeStatus = { ...off, state: "listening", me: annaAgentMe, delivered: 2 };
		expect(statusLine(off, own)).toBeUndefined();
		expect(statusLine(listening, { ...own, threads: ["msg_1"] })).toBe(
			"hub: on (@anna/agent, 1 thread here, 2 delivered)",
		);
		expect(statusLine(listening, { ...own, waiting: 3 })).toBe(
			"hub: on (@anna/agent, 0 threads here, 2 delivered; 3 wait elsewhere)",
		);
		expect(statusLine(listening, { mode: "all", threads: [], waiting: undefined })).toBe(
			"hub: on, every thread (@anna/agent, 2 delivered)",
		);
		expect(statusLine({ ...off, state: "no_agent_token" }, own)).toBe(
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
			own,
			"http://ignored.test",
		);
		expect(report).toBe(
			[
				"Hub bridge: on, but the hub is unreachable",
				"Server: http://hub.test",
				"Acting as: Anna's agent (@anna/agent), owner Anna (@anna)",
				"Threads: this session's only, none yet (reply in a thread, or /hub take <thread>)",
				"Delivered: 3",
				"Problem: cannot reach hub at http://hub.test: connection refused (retrying in 8s)",
			].join("\n"),
		);
	});

	it("says how to turn it on when off", () => {
		expect(statusReport(off, own, "http://127.0.0.1:8080")).toBe(
			[
				"Hub bridge: off",
				"Server: http://127.0.0.1:8080",
				"Delivered: 0",
				"Turn it on with /hub on (this session's threads) or /hub on --all (every thread), or start pi with HUB_BRIDGE=1 (or HUB_BRIDGE=all).",
			].join("\n"),
		);
	});

	it("lists this session's threads and says how many wait for the daemon", () => {
		const report = statusReport(
			{ ...off, state: "listening", server: "http://hub.test", me: annaAgentMe, delivered: 1 },
			{ mode: "own", threads: ["msg_1", "msg_2"], waiting: 3 },
			"http://hub.test",
		);
		expect(report).toContain("Threads: this session's only: msg_1, msg_2");
		expect(report).toContain(
			"Waiting outside this session: 3 threads, for your agent's daemon (hub daemon). No daemon running? /hub on --all takes them here.",
		);
		expect(
			statusReport(
				{ ...off, state: "listening", server: "http://hub.test", me: annaAgentMe },
				{ mode: "all", threads: [], waiting: undefined },
				"http://hub.test",
			),
		).toContain("Threads: every thread (/hub on --all)");
	});
});
