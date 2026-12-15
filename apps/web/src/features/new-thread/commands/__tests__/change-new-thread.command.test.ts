import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { newThreadChanged } from "../../store/new-thread.slice";
import { ChangeNewThreadCommand, changeNewThreadHandler } from "../change-new-thread.command";

describe("ChangeNewThreadCommand handler", () => {
	it("dispatches newThreadChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const change = { channel: "dev", change: { open: true } };

		await changeNewThreadHandler(ChangeNewThreadCommand(change), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([newThreadChanged(change)]);
	});
});
