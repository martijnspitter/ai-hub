import { describe, expect, it } from "vitest";
import {
	actionContextPublished,
	actionContextReducer,
	selectActionContext,
} from "../action-context.slice";
import { viewScopeEnded } from "../view-scope";

const select = (state: ReturnType<typeof actionContextReducer>) =>
	selectActionContext({ actionContext: state });

describe("action context slice", () => {
	it("is empty before any view publishes", () => {
		expect(select(actionContextReducer(undefined, { type: "init" }))).toEqual({
			contexts: [],
			data: {},
		});
	});

	it("combines what every view on screen published", () => {
		let state = actionContextReducer(
			undefined,
			actionContextPublished({ scope: "a", contexts: ["thread"], data: { closePath: "/me" } }),
		);
		state = actionContextReducer(
			state,
			actionContextPublished({ scope: "b", contexts: ["ask", "thread"], data: { askId: "ask_1" } }),
		);
		expect(select(state)).toEqual({
			contexts: ["thread", "ask"],
			data: { closePath: "/me", askId: "ask_1" },
		});
	});

	it("replaces a view's own publication and drops it when the view's scope ends", () => {
		let state = actionContextReducer(
			undefined,
			actionContextPublished({ scope: "a", contexts: ["ask"], data: { askId: "ask_1" } }),
		);
		state = actionContextReducer(
			state,
			actionContextPublished({ scope: "a", contexts: ["ask"], data: { askId: "ask_2" } }),
		);
		expect(select(state).data).toEqual({ askId: "ask_2" });

		expect(select(actionContextReducer(state, viewScopeEnded("a")))).toEqual({
			contexts: [],
			data: {},
		});
	});
});
