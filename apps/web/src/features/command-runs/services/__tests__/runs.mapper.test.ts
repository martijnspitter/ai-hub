import { describe, expect, it } from "vitest";
import type { Message } from "@/features/channels";
import type { CatalogCommand, Invocation } from "@/features/extensions";
import {
	isSuperseded,
	quoteOf,
	runAgainData,
	threadRuns,
	toPendingRuns,
	toResultCardOf,
} from "../runs.mapper";

const frame = (invocationId: string, args: Record<string, string>) => ({
	invocation_id: invocationId,
	extension_id: "hub",
	command_id: "review",
	command_title: "Review a pull request",
	invoker: { id: "usr_anna", handle: "anna", display_name: "Anna" },
	agent: { id: "agt_anna", handle: "anna/agent", display_name: "Anna's agent" },
	args,
	state: "done",
	layout: "tabs",
	answered_at: "2026-12-15T17:20:00Z",
});

const resultMessage = (
	id: string,
	invocationId: string,
	args = { pr: "acme/web-app#812" },
): Message => ({
	id,
	threadId: "msg_root",
	channelId: "spc_dev",
	author: { type: "agent", id: "agt_anna", handle: "anna/agent", display_name: "Anna's agent" },
	body: "Looks fine.",
	cards: [
		{
			type: "command_result",
			version: 1,
			data: {
				frame: frame(invocationId, args),
				headline: "Looks fine.",
				sections: [
					{ id: "overview", title: "Overview", elements: [{ kind: "text", body: "Fine." }] },
				],
			},
		},
	],
	via: null,
	createdAt: "2026-12-15T17:20:00Z",
	version: 1,
});

const output = { layout: "tabs", sections: [{ id: "overview", title: "Overview" }] };

const invocation = (id: string, extra: Partial<Invocation> = {}): Invocation => ({
	id,
	extensionId: "hub",
	commandId: "review",
	threadId: "msg_root",
	userId: "usr_me",
	state: "queued",
	runnerOffline: false,
	reason: "",
	args: { pr: "acme/web-app#812" },
	references: [],
	output,
	resultMessageId: null,
	...extra,
});

const catalog = [
	{ extensionId: "hub", id: "review", title: "Review a pull request" },
] as CatalogCommand[];

describe("isSuperseded", () => {
	const runs = threadRuns(
		[
			resultMessage("msg_a", "cmi_01a"),
			resultMessage("msg_c", "cmi_01c", { pr: "acme/web-app#900" }),
		],
		[invocation("cmi_01b")],
		"msg_root",
	);

	it("is a newer run of the same command with the same arguments in the thread, from a card or an event", () => {
		expect(runs.map((r) => r.invocationId)).toEqual(["cmi_01a", "cmi_01c", "cmi_01b"]);
		expect(
			isSuperseded(
				{
					invocationId: "cmi_01a",
					extensionId: "hub",
					commandId: "review",
					args: { pr: "acme/web-app#812" },
				},
				runs,
			),
		).toBe(true);
		expect(
			isSuperseded(
				{
					invocationId: "cmi_01b",
					extensionId: "hub",
					commandId: "review",
					args: { pr: "acme/web-app#812" },
				},
				runs,
			),
		).toBe(false);
	});

	it("isn't for other arguments or another command", () => {
		expect(
			isSuperseded(
				{
					invocationId: "cmi_00",
					extensionId: "hub",
					commandId: "review",
					args: { pr: "acme/web-app#1" },
				},
				runs,
			),
		).toBe(false);
		expect(
			isSuperseded(
				{
					invocationId: "cmi_00",
					extensionId: "hub",
					commandId: "standup",
					args: { pr: "acme/web-app#812" },
				},
				runs,
			),
		).toBe(false);
		expect(
			isSuperseded(
				{ invocationId: "cmi_00", extensionId: "hub", commandId: "review", args: {} },
				runs,
			),
		).toBe(false);
	});

	it("leaves out the runs of other threads and deleted results", () => {
		const other = threadRuns([], [invocation("cmi_09", { threadId: "msg_other" })], "msg_root");
		expect(other).toEqual([]);
		const deleted = {
			...resultMessage("msg_a", "cmi_01a"),
			deleted: { at: "2026-12-15T17:30:00Z", by: resultMessage("x", "y").author },
		};
		expect(threadRuns([deleted], [], "msg_root")).toEqual([]);
	});
});

describe("toResultCardOf", () => {
	it("marks the older card superseded once Run again's invocation arrives, and not the newer one", () => {
		const older = resultMessage("msg_a", "cmi_01a");
		const context = { messages: [older], invocations: [invocation("cmi_01b")], narrow: false };
		expect(toResultCardOf(older, context)?.result.frame.state).toBe("superseded");
		expect(toResultCardOf(older, { ...context, invocations: [] })?.result.frame.state).toBe("done");
		expect(toResultCardOf(null, context)).toBeNull();
	});
});

describe("quoteOf", () => {
	it("puts each line behind >, a blank one too, and a blank line after", () => {
		expect(quoteOf("**High** a title\n\nthe note\n")).toBe("> **High** a title\n>\n> the note\n\n");
	});
});

describe("runAgainData", () => {
	it("is the command, the thread and each argument as arg.<id>", () => {
		expect(
			runAgainData(
				{
					invocationId: "cmi_1",
					extensionId: "hub",
					commandId: "review",
					args: { pr: "acme/web-app#812" },
				},
				"msg_root",
			),
		).toEqual({
			extensionId: "hub",
			commandId: "review",
			threadId: "msg_root",
			"arg.pr": "acme/web-app#812",
		});
	});
});

describe("toPendingRuns", () => {
	const pending = (invocations: Invocation[], messages: Message[] = []) =>
		toPendingRuns(invocations, messages, "msg_root", "usr_me", catalog).map((r) => [
			r.result.frame.state,
			r.result.frame.meta,
			r.result.sections.length,
			r.runAgain?.["arg.pr"] ?? null,
		]);

	it("shows a run of a command with an output: queued, waiting, running with its sections; failed with Run again", () => {
		expect(pending([invocation("cmi_1")])).toEqual([["queued", "For your agent", 1, null]]);
		expect(pending([invocation("cmi_1", { runnerOffline: true })])).toEqual([
			["queued", "Waiting for your agent's runner", 1, null],
		]);
		expect(pending([invocation("cmi_1", { state: "running", userId: "usr_bob" })])).toEqual([
			["running", "For an agent", 1, null],
		]);
		expect(pending([invocation("cmi_1", { state: "failed", reason: "no gh" })])).toEqual([
			["failed", "For your agent", 0, "acme/web-app#812"],
		]);
		const [run] = toPendingRuns([invocation("cmi_1")], [], "msg_root", "usr_me", catalog);
		expect(run?.result.frame).toMatchObject({ command: "/review", title: "Review a pull request" });
	});

	it("leaves a run once its result is posted, once it is done, without an output, in another thread, or superseded", () => {
		expect(pending([invocation("cmi_1", { state: "running", resultMessageId: "msg_r" })])).toEqual(
			[],
		);
		expect(pending([invocation("cmi_1", { state: "done" })])).toEqual([]);
		expect(pending([invocation("cmi_1", { output: null })])).toEqual([]);
		expect(pending([invocation("cmi_1", { threadId: "msg_other" })])).toEqual([]);
		expect(pending([invocation("cmi_01a", { state: "failed" }), invocation("cmi_01b")])).toEqual([
			["queued", "For your agent", 1, null],
		]);
	});

	it("shows the newest three", () => {
		const many = ["a", "b", "c", "d"].map((x) => invocation(`cmi_${x}`, { args: { pr: x } }));
		expect(toPendingRuns(many, [], "msg_root", "usr_me", catalog).map((r) => r.result.key)).toEqual(
			["cmi_b", "cmi_c", "cmi_d"],
		);
	});
});
