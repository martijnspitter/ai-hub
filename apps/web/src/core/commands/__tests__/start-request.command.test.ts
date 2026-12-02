import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { requestStarted } from "@/core/store/requests.slice";
import { StartRequestCommand, startRequestHandler } from "../start-request.command";

describe("StartRequestCommand handler", () => {
	it("dispatches requestStarted exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const run = { scope: "s1", name: "space", run: "r1" };

		await startRequestHandler(StartRequestCommand(run), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([requestStarted(run)]);
	});
});
