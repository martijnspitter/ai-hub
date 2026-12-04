import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { commandCentreChanged } from "../../store/command-centre.slice";
import {
	ChangeCommandCentreCommand,
	changeCommandCentreHandler,
} from "../change-command-centre.command";

describe("ChangeCommandCentreCommand handler", () => {
	it("dispatches commandCentreChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];

		await changeCommandCentreHandler(ChangeCommandCentreCommand({ panel: "search" }), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([commandCentreChanged({ panel: "search" })]);
	});
});
