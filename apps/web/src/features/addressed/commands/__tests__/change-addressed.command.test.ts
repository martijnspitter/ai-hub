import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { addressedChanged } from "../../store/addressed.slice";
import { ChangeAddressedCommand, changeAddressedHandler } from "../change-addressed.command";

describe("ChangeAddressedCommand handler", () => {
	it("dispatches addressedChanged exactly once", () => {
		const dispatched: UnknownAction[] = [];
		const change = { conversationId: "spc_dm", handles: [] };

		void changeAddressedHandler(ChangeAddressedCommand(change), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([addressedChanged(change)]);
	});
});
