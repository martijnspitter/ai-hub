import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import {
	closeConfirmationDismissed,
	closeConfirmationShown,
} from "../../store/close-confirmations.slice";
import {
	ChangeCloseConfirmationCommand,
	changeCloseConfirmationHandler,
} from "../change-close-confirmation.command";

function run(change: "dismiss" | "shown") {
	const dispatched: UnknownAction[] = [];
	changeCloseConfirmationHandler(ChangeCloseConfirmationCommand({ threadId: "msg_1", change }), {
		dispatch: (action) => dispatched.push(action),
	});
	return dispatched;
}

describe("ChangeCloseConfirmationCommand handler", () => {
	it("is a local command", () => {
		expect(ChangeCloseConfirmationCommand({ threadId: "msg_1", change: "dismiss" }).kind).toBe(
			"local",
		);
	});

	it("dispatches once: dismissed", () => {
		expect(run("dismiss")).toEqual([closeConfirmationDismissed("msg_1")]);
	});

	it("dispatches once: shown", () => {
		expect(run("shown")).toEqual([closeConfirmationShown("msg_1")]);
	});
});
