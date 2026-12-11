import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { connectionRevocationChanged } from "../../store/connections.slice";
import {
	ChangeConnectionRevocationCommand,
	changeConnectionRevocationHandler,
} from "../change-connection-revocation.command";

describe("ChangeConnectionRevocationCommand handler", () => {
	it("dispatches connectionRevocationChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const change = { scope: "s1", revocation: { id: "con_gh", kind: "github" } };
		await changeConnectionRevocationHandler(ChangeConnectionRevocationCommand(change), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(dispatched).toEqual([connectionRevocationChanged(change)]);
	});
});
