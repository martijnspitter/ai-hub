import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { RunCommandRequest } from "../../types/extensions.types";
import { createRunCommandHandler, RunCommandCommand, runCommandOf } from "../run-command.command";

const request: RunCommandRequest = {
	extensionId: "acme-flow",
	commandId: "gate",
	thread: "msg_1",
	args: { ticket: "430" },
};

describe("RunCommandCommand handler", () => {
	it("is the remote run_command command", () => {
		expect(RunCommandCommand(request)).toMatchObject({ type: "run_command", kind: "remote" });
	});

	it("queues the invocation with the command's idempotency key and dispatches nothing", async () => {
		const dispatched: UnknownAction[] = [];
		const ran: { request: RunCommandRequest; key: string }[] = [];
		const handler = createRunCommandHandler({
			listCommands: async () => [],
			threadReferences: async () => [],
			runCommand: async (r, key) => {
				ran.push({ request: r, key });
				return "msg_1";
			},
		});
		const thread = await handler(withIdempotencyKey(RunCommandCommand(request), "k1"), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(ran).toEqual([{ request, key: "k1" }]);
		expect(dispatched).toEqual([]);
		// The thread it runs in: what a command started in a new thread opens.
		expect(thread).toBe("msg_1");
	});

	it("takes the channel to start a thread in, and the thread's first line (#769)", () => {
		expect(
			runCommandOf({
				extensionId: "hub",
				commandId: "standup",
				spaceId: "chn_1",
				title: "Standup",
				repo: "github.com/acme/api",
			}),
		).toMatchObject({
			payload: {
				thread: "",
				space: "chn_1",
				title: "Standup",
				repo: "github.com/acme/api",
				args: {},
			},
		});
		// A title without a channel names no thread to start.
		expect(
			runCommandOf({ extensionId: "hub", commandId: "standup", threadId: "msg_1", title: "x" })
				?.payload,
		).toEqual({
			extensionId: "hub",
			commandId: "standup",
			thread: "msg_1",
			args: {},
		});
	});
});
