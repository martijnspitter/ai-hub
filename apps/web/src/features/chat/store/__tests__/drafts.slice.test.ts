import { describe, expect, it } from "vitest";
import { viewScopeEnded } from "@/core/store/view-scope";
import { draftChanged, draftsReducer, emptyDraft, selectDraft } from "../drafts.slice";

const draftOf = (state: ReturnType<typeof draftsReducer>, scope: string) =>
	selectDraft({ drafts: state }, scope);

describe("drafts slice", () => {
	it("starts empty", () => {
		expect(draftOf(draftsReducer(undefined, { type: "init" }), "s1")).toEqual(emptyDraft);
	});

	it("keeps what is typed, per composer", () => {
		const state = draftsReducer(
			undefined,
			draftChanged({ scope: "s1", change: { text: "hi @an", caret: 6 } }),
		);

		expect(draftOf(state, "s1")).toEqual({ ...emptyDraft, text: "hi @an", caret: 6 });
		expect(draftOf(state, "s2")).toEqual(emptyDraft);
	});

	it("places a caret after rendering once: the next change clears it", () => {
		let state = draftsReducer(
			undefined,
			draftChanged({ scope: "s1", change: { text: "@anna ", caret: 6, caretAfterRender: 6 } }),
		);
		expect(draftOf(state, "s1").caretAfterRender).toBe(6);

		state = draftsReducer(state, draftChanged({ scope: "s1", change: { caret: 6 } }));
		expect(draftOf(state, "s1").caretAfterRender).toBeNull();
	});

	it("forgets a draft when its view scope ends", () => {
		let state = draftsReducer(undefined, draftChanged({ scope: "s1", change: { text: "hi" } }));
		state = draftsReducer(state, viewScopeEnded("s1"));

		expect(draftOf(state, "s1")).toEqual(emptyDraft);
	});
});
