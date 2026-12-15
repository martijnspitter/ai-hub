import { describe, expect, it } from "vitest";
import type { Invocation } from "../../types/extensions.types";
import { toInvocationLines } from "../invocation.mapper";

const invocation = (id: string, extra: Partial<Invocation> = {}): Invocation => ({
	id,
	extensionId: "acme-flow",
	commandId: "gate",
	threadId: "msg_1",
	userId: "usr_me",
	state: "queued",
	runnerOffline: false,
	reason: "",
	args: {},
	references: [],
	output: null,
	resultMessageId: null,
	...extra,
});

const lines = (list: Invocation[], me: string | null = "usr_me") =>
	toInvocationLines(list, "msg_1", me).map((line) => [line.state, line.text, line.note]);

describe("toInvocationLines", () => {
	it("has no line for a command that declares an output: its run is the result card's frame (#752)", () => {
		const output = { layout: "tabs", sections: [{ id: "overview", title: "Overview" }] };
		expect(lines([invocation("cmi_1", { output }), invocation("cmi_2")])).toEqual([
			["queued", "/gate is queued for your agent.", ""],
		]);
	});

	it("says where an invocation is: queued, waiting for the runner, running, failed with the reason", () => {
		expect(lines([invocation("cmi_1")])).toEqual([
			["queued", "/gate is queued for your agent.", ""],
		]);
		expect(lines([invocation("cmi_1", { runnerOffline: true })])).toEqual([
			["waiting", "/gate is waiting for your agent's runner.", ""],
		]);
		expect(lines([invocation("cmi_1", { state: "running" })])).toEqual([
			["running", "/gate is running with your agent.", ""],
		]);
		expect(
			lines([invocation("cmi_1", { state: "failed", reason: "the prompt file is missing" })]),
		).toEqual([["failed", "/gate failed.", "the prompt file is missing"]]);
	});

	it("shows no line for a done invocation: its answer is the agent's reply", () => {
		expect(
			lines([
				invocation("cmi_1", { state: "done" }),
				invocation("cmi_2", { state: "running", commandId: "summarize" }),
			]),
		).toEqual([["running", "/summarize is running with your agent.", ""]]);
		expect(lines([invocation("cmi_1", { state: "done" })])).toEqual([]);
	});

	it("says an agent, not yours, for what someone else's agent runs", () => {
		expect(lines([invocation("cmi_1", { userId: "usr_other" })])[0]?.[1]).toBe(
			"/gate is queued for an agent.",
		);
	});

	it("keeps the thread's own, the newest three, oldest first", () => {
		const list = [
			invocation("cmi_1"),
			invocation("cmi_2", { threadId: "msg_2" }),
			invocation("cmi_3"),
			invocation("cmi_4"),
			invocation("cmi_5"),
		];
		expect(toInvocationLines(list, "msg_1", null).map((line) => line.id)).toEqual([
			"cmi_3",
			"cmi_4",
			"cmi_5",
		]);
	});
});
