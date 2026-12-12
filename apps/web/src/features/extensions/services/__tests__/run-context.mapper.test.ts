import { describe, expect, it } from "vitest";
import { runCommandOf } from "../../commands/run-command.command";
import { toRunContext } from "../run-context.mapper";

describe("the run context", () => {
	it("carries the command, the thread and each argument as strings, and reads them back", () => {
		const context = toRunContext({
			extensionId: "acme-flow",
			commandId: "gate",
			threadId: "msg_1",
			args: { ticket: "430", depth: "long" },
		});
		expect(context).toEqual({
			extensionId: "acme-flow",
			commandId: "gate",
			threadId: "msg_1",
			"arg.ticket": "430",
			"arg.depth": "long",
		});
		expect(runCommandOf(context)?.payload).toEqual({
			extensionId: "acme-flow",
			commandId: "gate",
			thread: "msg_1",
			args: { ticket: "430", depth: "long" },
		});
	});

	it("marks a run asked from a form, and reads no command from a context without one", () => {
		expect(
			toRunContext({ extensionId: "a", commandId: "b", threadId: "", args: {}, form: true }).form,
		).toBe("true");
		expect(runCommandOf({ threadId: "msg_1" })).toBeNull();
		expect(runCommandOf({ extensionId: "a", commandId: "b" })?.payload.thread).toBe("");
	});
});
