import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { stopConfirmationChanged } from "../../store/work.slice";
import {
	ChangeStopConfirmationCommand,
	changeStopConfirmationHandler,
} from "../change-stop-confirmation.command";

describe("ChangeStopConfirmationCommand handler", () => {
	it("dispatches stopConfirmationChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const confirmation = { kind: "session" as const, sessionId: "ses_1", label: "Fix it" };

		await changeStopConfirmationHandler(ChangeStopConfirmationCommand({ confirmation }), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([stopConfirmationChanged(confirmation)]);
	});
});
