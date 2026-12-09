import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { askContextChanged } from "../../store/ask-contexts.slice";
import { ChangeAskContextCommand, changeAskContextHandler } from "../change-ask-context.command";

describe("ChangeAskContextCommand handler", () => {
	it("is a local change_ask_context command", () => {
		expect(ChangeAskContextCommand({ askId: "ask_1", expanded: true })).toMatchObject({
			type: "change_ask_context",
			kind: "local",
		});
	});

	it("opens or closes the ask's context (one dispatch)", () => {
		const dispatched: UnknownAction[] = [];
		const payload = { askId: "ask_1", expanded: true };

		changeAskContextHandler(ChangeAskContextCommand(payload), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([askContextChanged(payload)]);
	});
});
