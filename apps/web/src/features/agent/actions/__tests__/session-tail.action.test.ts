import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { CopySessionTailCommand } from "../../commands/copy-session-tail.command";
import { sessionTailActions } from "../session-tail.action";

describe("session.copyTailCommand", () => {
	const [copy] = sessionTailActions;

	it("copies the tail command of the session, with where to run it", () => {
		expect(copy?.command(contextOf({ sessionId: "ses_1", runnerName: "anna-mbp" }))).toEqual(
			CopySessionTailCommand({ sessionId: "ses_1", runnerName: "anna-mbp" }),
		);
	});

	it("works without a runner name and creates nothing without a session", () => {
		expect(copy?.command(contextOf({ sessionId: "ses_1" }))).toEqual(
			CopySessionTailCommand({ sessionId: "ses_1", runnerName: "" }),
		);
		expect(copy?.command(emptyActionContext)).toBeNull();
	});
});
