import { describe, expect, it } from "vitest";
import { contextOf } from "@/core/actions/action";
import { ChangeAskContextCommand } from "../../commands/change-ask-context.command";
import { askContextActions } from "../ask-context.action";

describe("ask context action", () => {
	it("context (space) opens a folded ask's context and folds an open one; nothing without a context", () => {
		const [action] = askContextActions;
		if (!action) {
			throw new Error("ask.context");
		}
		expect(action.keybinding).toBe("space");
		expect(
			action.command(contextOf({ askId: "ask_1", hasContext: "true", expanded: "false" })),
		).toEqual(ChangeAskContextCommand({ askId: "ask_1", expanded: true }));
		expect(
			action.command(contextOf({ askId: "ask_1", hasContext: "true", expanded: "true" })),
		).toEqual(ChangeAskContextCommand({ askId: "ask_1", expanded: false }));
		expect(action.command(contextOf({ askId: "ask_1" }))).toBeNull();
	});
});
