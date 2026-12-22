import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { draftChanged } from "../../store/drafts.slice";
import { ChangeDraftCommand, createChangeDraftHandler } from "../change-draft.command";

function run(payload: Parameters<typeof ChangeDraftCommand>[0]) {
	const dispatched: UnknownAction[] = [];
	const saved: Array<[string, string]> = [];
	const handler = createChangeDraftHandler({
		load: () => "",
		save: (key, text) => void saved.push([key, text]),
	});
	void handler(ChangeDraftCommand(payload), { dispatch: (action) => dispatched.push(action) });
	return { dispatched, saved };
}

describe("ChangeDraftCommand handler", () => {
	it("dispatches draftChanged exactly once", () => {
		const change = { scope: "s1", change: { text: "hi", active: 0 } };

		const { dispatched, saved } = run(change);

		expect(dispatched).toEqual([draftChanged(change)]);
		expect(saved).toEqual([]);
	});

	it("keeps the text for the tab when the composer has a key", () => {
		const { dispatched, saved } = run({
			scope: "s1",
			change: { text: "hi", active: 0 },
			persistKey: "k",
		});

		expect(dispatched).toEqual([draftChanged({ scope: "s1", change: { text: "hi", active: 0 } })]);
		expect(saved).toEqual([["k", "hi"]]);
	});

	it("does not touch the saved text for a caret report", () => {
		expect(run({ scope: "s1", change: { before: "hi" }, persistKey: "k" }).saved).toEqual([]);
	});
});
