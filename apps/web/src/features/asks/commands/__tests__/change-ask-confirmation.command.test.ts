import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { askConfirmationChanged } from "../../store/ask-confirmations.slice";
import {
	ChangeAskConfirmationCommand,
	changeAskConfirmationHandler,
} from "../change-ask-confirmation.command";

describe("ChangeAskConfirmationCommand handler", () => {
	it("dispatches askConfirmationChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const change = {
			scope: "s1",
			confirmation: { itemId: null, askId: "ask_1", answer: "approve" },
		};

		await changeAskConfirmationHandler(ChangeAskConfirmationCommand(change), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([askConfirmationChanged(change)]);
	});
});
