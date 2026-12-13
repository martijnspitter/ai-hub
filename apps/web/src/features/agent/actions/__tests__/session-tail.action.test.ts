import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext, isAvailable } from "@/core/actions/action";
import { CopySessionTailCommand } from "../../commands/copy-session-tail.command";
import { OpenSessionViewCommand } from "../../commands/open-session-view.command";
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

	it("is replaced by Watch live where the session's runner reports a viewer", () => {
		expect(copy?.command(contextOf({ sessionId: "ses_1", viewers: "rex" }))).toBeNull();
	});
});

describe("session.watch", () => {
	const watch = sessionTailActions.find((a) => a.id === "session.watch");

	it("is on your own agent's sessions, next to copying the command", () => {
		expect(watch?.where).toBe("own-session");
	});

	it("opens the view of the session when its runner reports a viewer", () => {
		expect(
			watch?.command(contextOf({ sessionId: "ses_1", runnerName: "anna-mbp", viewers: "rex" })),
		).toEqual(OpenSessionViewCommand({ sessionId: "ses_1", runnerName: "anna-mbp" }));
	});

	it("is not offered without a viewer or without a session", () => {
		expect(watch?.command(contextOf({ sessionId: "ses_1", runnerName: "anna-mbp" }))).toBeNull();
		expect(watch?.command(contextOf({ sessionId: "ses_1", viewers: "" }))).toBeNull();
		expect(watch?.command(contextOf({ viewers: "rex" }))).toBeNull();
		expect(watch && isAvailable(watch, emptyActionContext)).toBe(false);
	});
});
