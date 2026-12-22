import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { draftChanged } from "../../store/drafts.slice";
import { createRestoreDraftHandler, RestoreDraftCommand } from "../restore-draft.command";

function run(saved: string) {
	const dispatched: UnknownAction[] = [];
	const handler = createRestoreDraftHandler({ load: () => saved, save: () => {} });
	void handler(RestoreDraftCommand({ scope: "s1", persistKey: "k" }), {
		dispatch: (action) => dispatched.push(action),
	});
	return dispatched;
}

describe("RestoreDraftCommand handler", () => {
	it("brings the saved text back with the caret after it, in one dispatch", () => {
		expect(run("hello")).toEqual([
			draftChanged({ scope: "s1", change: { text: "hello", before: "hello", atStart: true } }),
		]);
	});

	it("puts the caret on the last line, which is not the first", () => {
		expect(run("a\nb @an")).toEqual([
			draftChanged({ scope: "s1", change: { text: "a\nb @an", before: "b @an", atStart: false } }),
		]);
	});

	it("dispatches nothing when nothing was saved", () => {
		expect(run("")).toEqual([]);
	});
});
