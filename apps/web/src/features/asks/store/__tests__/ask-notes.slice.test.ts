import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import { askNoteChanged, askNotesReducer } from "../ask-notes.slice";
import { answerDiscarded, answerQueued, askAnswering } from "../pending-answers.slice";

const typed = askNotesReducer(
	undefined,
	askNoteChanged({ askId: "ask_1", change: { open: true, text: "Keep the old endpoint." } }),
);

describe("askNotes slice", () => {
	it("keeps the open field and its text by ask, and merges changes", () => {
		expect(typed).toEqual({ ask_1: { open: true, text: "Keep the old endpoint." } });
		expect(
			askNotesReducer(typed, askNoteChanged({ askId: "ask_1", change: { text: "Keep it." } })),
		).toEqual({ ask_1: { open: true, text: "Keep it." } });
	});

	it("goes with the answer: queued or sent; an undo does not bring it back", () => {
		const queued = answerQueued({ itemId: null, askId: "ask_1", answer: "approve" });
		expect(askNotesReducer(typed, queued)).toEqual({});
		expect(askNotesReducer(typed, askAnswering({ itemId: null, askId: "ask_1" }))).toEqual({});
		const undone = askNotesReducer(askNotesReducer(typed, queued), answerDiscarded("ask_1"));
		expect(undone).toEqual({});
	});

	it("leaves the notes of other asks, and goes on sign out", () => {
		const two = askNotesReducer(typed, askNoteChanged({ askId: "ask_2", change: { open: true } }));
		const queued = answerQueued({ itemId: null, askId: "ask_1", answer: "approve" });
		expect(Object.keys(askNotesReducer(two, queued))).toEqual(["ask_2"]);
		expect(askNotesReducer(two, signedOut())).toEqual({});
	});
});
