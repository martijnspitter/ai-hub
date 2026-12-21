import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { orgDraftChanged } from "../../store/org.slice";
import { ChangeOrgDraftCommand, changeOrgDraftHandler } from "../change-org-draft.command";

describe("ChangeOrgDraftCommand handler", () => {
	it("dispatches orgDraftChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const change = { scope: "s1", change: { name: "Acme" } };
		await changeOrgDraftHandler(ChangeOrgDraftCommand(change), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(dispatched).toEqual([orgDraftChanged(change)]);
	});
});
