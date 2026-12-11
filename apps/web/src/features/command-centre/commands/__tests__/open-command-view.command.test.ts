import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import { commandCentreChanged } from "../../store/command-centre.slice";
import { createOpenCommandViewHandler } from "../open-command-view.command";

describe("OpenCommandViewCommand handler", () => {
	it("dispatches commandCentreChanged exactly once, opening in the view with the text", async () => {
		const dispatched: UnknownAction[] = [];

		const handler = createOpenCommandViewHandler({ now: () => 99, resumable: () => [] });
		await handler(OpenCommandViewCommand({ view: "search", query: "mig" }), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([
			commandCentreChanged({
				panel: "search",
				view: "search",
				query: "mig",
				at: 99,
				resumable: [],
			}),
		]);
	});
});
