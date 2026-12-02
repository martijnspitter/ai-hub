import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { requestSettled } from "@/core/store/requests.slice";
import { SettleRequestCommand, settleRequestHandler } from "../settle-request.command";

describe("SettleRequestCommand handler", () => {
	it("dispatches requestSettled exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const settled = { scope: "s1", name: "space", run: "r1", ok: false };

		await settleRequestHandler(SettleRequestCommand(settled), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([requestSettled(settled)]);
	});
});
