import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { scheduledCancellationChanged } from "../../store/scheduled-cancellations.slice";
import {
	ChangeScheduledCancellationCommand,
	changeScheduledCancellationHandler,
} from "../change-scheduled-cancellation.command";

describe("ChangeScheduledCancellationCommand handler", () => {
	it("is a local command that dispatches scheduledCancellationChanged exactly once", () => {
		const payload = {
			scope: "s1",
			cancellation: { id: "sch_1", where: "#dev", snippet: "Restart the swarm" },
		};
		const dispatched: UnknownAction[] = [];
		void changeScheduledCancellationHandler(ChangeScheduledCancellationCommand(payload), {
			dispatch: (action) => dispatched.push(action),
		});
		expect(ChangeScheduledCancellationCommand(payload).kind).toBe("local");
		expect(dispatched).toEqual([scheduledCancellationChanged(payload)]);
	});
});
