import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withdrawalChanged } from "../../store/hub-commands.slice";
import { ChangeWithdrawalCommand, changeWithdrawalHandler } from "../change-withdrawal.command";

describe("ChangeWithdrawalCommand handler", () => {
	it("dispatches withdrawalChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const change = { scope: "s1", withdrawal: { extensionId: "acme-oncall", name: "On-call" } };
		await changeWithdrawalHandler(ChangeWithdrawalCommand(change), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(dispatched).toEqual([withdrawalChanged(change)]);
	});
});
