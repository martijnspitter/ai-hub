import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { testMessageChanged } from "../../store/proof.slice";
import { ChangeTestMessageCommand, changeTestMessageHandler } from "../change-test-message.command";

describe("ChangeTestMessageCommand handler", () => {
	it("is a local command that dispatches testMessageChanged exactly once", () => {
		const payload = { scope: "s1", body: "Hi" };
		const dispatched: UnknownAction[] = [];
		void changeTestMessageHandler(ChangeTestMessageCommand(payload), {
			dispatch: (action) => dispatched.push(action),
		});
		expect(ChangeTestMessageCommand(payload).kind).toBe("local");
		expect(dispatched).toEqual([testMessageChanged(payload)]);
	});
});
