import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { RunCommandRequest } from "../../types/extensions.types";
import { createRunCommandHandler, RunCommandCommand } from "../run-command.command";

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
			},
		});
		await handler(withIdempotencyKey(RunCommandCommand(request), "k1"), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(ran).toEqual([{ request, key: "k1" }]);
		expect(dispatched).toEqual([]);
	});
});
