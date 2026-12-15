import { describe, expect, it } from "vitest";
import { contextOf } from "@/core/actions/action";
import { commandRunsActions } from "../command-runs.action";

const action = (id: string) => commandRunsActions.find((a) => a.id === id);

describe("commandResult.copy", () => {
	it("puts the card's Markdown on the clipboard", () => {
		expect(
			action("commandResult.copy")?.command(contextOf({ markdown: "**/review**" })),
		).toMatchObject({
			type: "copy_text",
			payload: { text: "**/review**" },
		});
		expect(action("commandResult.copy")?.command(contextOf({}))).toBeNull();
	});
});
