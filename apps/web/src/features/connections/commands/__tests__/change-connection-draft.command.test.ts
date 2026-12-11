import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { connectionDraftChanged } from "../../store/connections.slice";
import {
	ChangeConnectionDraftCommand,
	changeConnectionDraftHandler,
} from "../change-connection-draft.command";

describe("ChangeConnectionDraftCommand handler", () => {
	it("dispatches connectionDraftChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const change = { scope: "s1", change: { appId: "123" } };
		await changeConnectionDraftHandler(ChangeConnectionDraftCommand(change), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(dispatched).toEqual([connectionDraftChanged(change)]);
	});
});
