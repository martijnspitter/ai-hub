import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import { ChangeStopConfirmationCommand } from "../../commands/change-stop-confirmation.command";
import { StopThreadSessionCommand } from "../../commands/stop-thread-session.command";
import { workSessionActions } from "../work-session.action";

const [choose, confirmStop, dismiss, stop] = workSessionActions;

describe("session.choose", () => {
	it("is always there: it opens the sessions view", () => {
		expect(choose?.command(emptyActionContext)).toEqual(
			OpenCommandViewCommand({ view: "work.sessionsToStop" }),
		);
	});
});

describe("session.confirmStop", () => {
	it("asks to confirm the session's stop", () => {
		expect(confirmStop?.command(contextOf({ sessionId: "ses_1", label: "Fix it" }))).toEqual(
			ChangeStopConfirmationCommand({
				confirmation: { kind: "session", sessionId: "ses_1", label: "Fix it" },
			}),
		);
		expect(confirmStop?.command(emptyActionContext)).toBeNull();
	});
});

describe("stop.dismiss", () => {
	it("closes the confirmation without stopping anything", () => {
		expect(dismiss?.command(contextOf({ dismiss: "true" }))).toEqual(
			ChangeStopConfirmationCommand({ confirmation: null }),
		);
		expect(dismiss?.command(emptyActionContext)).toBeNull();
	});
});

describe("session.stop", () => {
	it("asks for the session to stop", () => {
		expect(stop?.command(contextOf({ sessionId: "ses_1" }))).toEqual(
			StopThreadSessionCommand({ sessionId: "ses_1" }),
		);
	});

	it("creates nothing without a session", () => {
		expect(stop?.command(emptyActionContext)).toBeNull();
	});
});
