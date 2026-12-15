import { describe, expect, it } from "vitest";
import { viewScopeEnded } from "@/core/store/view-scope";
import {
	draftChanged,
	draftsReducer,
	emptyDraft,
	selectDraft,
	textAppended,
} from "../drafts.slice";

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

	it("starts a mention at the end of the draft, after a space when the text doesn't end in one", () => {
		const empty = draftsReducer(
			undefined,
			textAppended({ scope: "s1", text: "@", separator: " " }),
		);
		expect(draftOf(empty, "s1")).toMatchObject({ text: "@", caret: 1, caretAfterRender: 1 });

		const typed = draftsReducer(
			undefined,
			draftChanged({ scope: "s1", change: { text: "please look", caret: 11, dismissedAt: 3 } }),
		);
		expect(
			draftOf(draftsReducer(typed, textAppended({ scope: "s1", text: "@", separator: " " })), "s1"),
		).toMatchObject({
			text: "please look @",
			caret: 13,
			caretAfterRender: 13,
			dismissedAt: null,
		});

		const spaced = draftsReducer(
			undefined,
			draftChanged({ scope: "s1", change: { text: "hi ", caret: 3 } }),
		);
		expect(
			draftOf(draftsReducer(spaced, textAppended({ scope: "s1", text: "@", separator: " " })), "s1")
				.text,
		).toBe("hi @");
	});

	it("quotes at the end of the draft after a blank line, the caret after it (#752)", () => {
		const typed = draftsReducer(
			undefined,
			draftChanged({ scope: "s1", change: { text: "About this: ", caret: 12 } }),
		);
		const quoted = draftsReducer(
			typed,
			textAppended({ scope: "s1", text: "> a hunk\n\n", separator: "\n\n" }),
		);
		expect(draftOf(quoted, "s1")).toMatchObject({
			text: "About this:\n\n> a hunk\n\n",
			caret: 23,
			caretAfterRender: 23,
		});
	});
});
