import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { StopThreadSessionCommand } from "../../commands/stop-thread-session.command";
import { workSessionActions } from "../work-session.action";

describe("session.stop", () => {
	const [stop] = workSessionActions;

	it("asks for the session to stop", () => {
		expect(stop?.command(contextOf({ sessionId: "ses_1" }))).toEqual(
			StopThreadSessionCommand({ sessionId: "ses_1" }),
		);
	});

	it("creates nothing without a session", () => {
		expect(stop?.command(emptyActionContext)).toBeNull();
	});
});
