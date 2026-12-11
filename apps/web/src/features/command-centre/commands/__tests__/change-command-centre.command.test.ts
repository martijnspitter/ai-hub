import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { commandCentreChanged } from "../../store/command-centre.slice";
import {
	ChangeCommandCentreCommand,
	createChangeCommandCentreHandler,
} from "../change-command-centre.command";

describe("ChangeCommandCentreCommand handler", () => {
	it("dispatches commandCentreChanged exactly once, stamping the time and the resumable views", async () => {
		const dispatched: UnknownAction[] = [];
		const handler = createChangeCommandCentreHandler({
			now: () => 1234,
			resumable: () => ["search"],
		});

		await handler(ChangeCommandCentreCommand({ panel: "search" }), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([
			commandCentreChanged({ panel: "search", at: 1234, resumable: ["search"] }),
		]);
	});
});
