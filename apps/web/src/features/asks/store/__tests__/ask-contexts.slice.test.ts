import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import { askContextChanged, askContextsReducer } from "../ask-contexts.slice";

const open = askContextsReducer(undefined, askContextChanged({ askId: "ask_1", expanded: true }));

describe("askContexts slice", () => {
	it("opens and closes the context by ask", () => {
		expect(open).toEqual({ ask_1: true });
		expect(
			askContextsReducer(open, askContextChanged({ askId: "ask_1", expanded: false })),
		).toEqual({});
	});

	it("leaves other asks open, and goes on sign out", () => {
		const two = askContextsReducer(open, askContextChanged({ askId: "ask_2", expanded: true }));
		expect(askContextsReducer(two, askContextChanged({ askId: "ask_1", expanded: false }))).toEqual(
			{
				ask_2: true,
			},
		);
		expect(askContextsReducer(two, signedOut())).toEqual({});
	});
});
