import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { withQuietFailure } from "@/core/commands/command";
import { NeedsThreadCommand } from "../../commands/needs-thread.command";
import { RunCommandCommand } from "../../commands/run-command.command";
import { toRunContext } from "../../services/run-context.mapper";
import { extensionsActions } from "../extensions.action";

const [run] = extensionsActions;
const asked = (threadId: string, form = false) =>
	contextOf(
		toRunContext({
			extensionId: "acme-flow",
			commandId: "gate",
			threadId,
			args: { ticket: "430" },
			form,
		}),
	);

describe("extensions.run", () => {
	it("runs the command in the thread with its arguments", () => {
		expect(run?.command(asked("msg_1"))).toEqual(
			RunCommandCommand({
				extensionId: "acme-flow",
				commandId: "gate",
				thread: "msg_1",
				args: { ticket: "430" },
			}),
		);
	});

	it("from a form fails quietly: the form shows the refusal itself", () => {
		const command = run?.command(asked("msg_1", true));
		expect(command).toEqual(
			withQuietFailure(
				RunCommandCommand({
					extensionId: "acme-flow",
					commandId: "gate",
					thread: "msg_1",
					args: { ticket: "430" },
				}),
			),
		);
	});

	it("says a command needs a thread when none is on screen", () => {
		expect(run?.command(asked(""))).toEqual(NeedsThreadCommand());
	});

	it("is not available without a command", () => {
		expect(run?.command(emptyActionContext)).toBeNull();
	});
});
