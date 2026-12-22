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
			draftChanged({ scope: "s1", change: { text: "hi @an", before: "hi @an" } }),
		);

		expect(draftOf(state, "s1")).toEqual({ ...emptyDraft, text: "hi @an", before: "hi @an" });
		expect(draftOf(state, "s2")).toEqual(emptyDraft);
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
		expect(draftOf(empty, "s1")).toMatchObject({ text: "@", before: "@", atStart: true });

		const typed = draftsReducer(
			undefined,
			draftChanged({
				scope: "s1",
				change: { text: "please look", before: "please look", dismissedAt: 3 },
			}),
		);
		expect(
			draftOf(draftsReducer(typed, textAppended({ scope: "s1", text: "@", separator: " " })), "s1"),
		).toMatchObject({
			text: "please look @",
			before: "please look @",
			dismissedAt: null,
		});

		const spaced = draftsReducer(undefined, draftChanged({ scope: "s1", change: { text: "hi " } }));
		expect(
			draftOf(draftsReducer(spaced, textAppended({ scope: "s1", text: "@", separator: " " })), "s1")
				.text,
		).toBe("hi @");
	});

	it("quotes at the end of the draft after a blank line, the caret on its last line (#752)", () => {
		const typed = draftsReducer(
			undefined,
			draftChanged({ scope: "s1", change: { text: "About this: " } }),
		);
		const quoted = draftsReducer(
			typed,
			textAppended({ scope: "s1", text: "> a hunk\n\n", separator: "\n\n" }),
		);
		expect(draftOf(quoted, "s1")).toMatchObject({
			text: "About this:\n\n> a hunk\n\n",
			before: "",
			atStart: false,
		});
	});
});
