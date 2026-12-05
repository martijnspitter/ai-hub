import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { searchDraftChanged } from "../../store/search.slice";
import { ChangeSearchDraftCommand, changeSearchDraftHandler } from "../change-search-draft.command";

describe("ChangeSearchDraftCommand handler", () => {
	it("is a local command and dispatches the change once", () => {
		const dispatched: UnknownAction[] = [];
		const change = { scope: "s", base: "a", text: "ab" };
		const command = ChangeSearchDraftCommand(change);
		expect(command).toMatchObject({ type: "change_search_draft", kind: "local" });
		changeSearchDraftHandler(command, { dispatch: (action) => dispatched.push(action) });
		expect(dispatched).toEqual([searchDraftChanged(change)]);
	});
});
