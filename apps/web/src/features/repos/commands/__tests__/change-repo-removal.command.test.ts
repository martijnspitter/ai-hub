import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { repoRemovalChanged } from "../../store/repos.slice";
import { ChangeRepoRemovalCommand, changeRepoRemovalHandler } from "../change-repo-removal.command";

describe("ChangeRepoRemovalCommand handler", () => {
	it("dispatches repoRemovalChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const change = { scope: "s1", removal: null };
		await changeRepoRemovalHandler(ChangeRepoRemovalCommand(change), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(dispatched).toEqual([repoRemovalChanged(change)]);
	});
});
