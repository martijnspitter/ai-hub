import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { askNoteChanged } from "../../store/ask-notes.slice";
import { ChangeAskNoteCommand, changeAskNoteHandler } from "../change-ask-note.command";

describe("ChangeAskNoteCommand handler", () => {
	it("is a local change_ask_note command", () => {
		expect(ChangeAskNoteCommand({ askId: "ask_1", change: { open: true } })).toMatchObject({
			type: "change_ask_note",
			kind: "local",
		});
	});

	it("changes the ask's note draft (one dispatch)", () => {
		const dispatched: UnknownAction[] = [];
		const payload = { askId: "ask_1", change: { text: "Keep it a week." } };

		changeAskNoteHandler(ChangeAskNoteCommand(payload), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([askNoteChanged(payload)]);
	});
});
