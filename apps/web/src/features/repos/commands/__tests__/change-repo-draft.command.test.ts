import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { repoDraftChanged } from "../../store/repos.slice";
import { ChangeRepoDraftCommand, changeRepoDraftHandler } from "../change-repo-draft.command";

describe("ChangeRepoDraftCommand handler", () => {
	it("dispatches repoDraftChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const change = { scope: "s1", change: { remote: "x/y" } };
		await changeRepoDraftHandler(ChangeRepoDraftCommand(change), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(dispatched).toEqual([repoDraftChanged(change)]);
	});
});
