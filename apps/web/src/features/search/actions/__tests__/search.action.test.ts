import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { searchActions } from "../search.action";

const action = (id: string) => {
	const found = searchActions.find((candidate) => candidate.id === id);
	if (!found) {
		throw new Error(id);
	}
	return found;
};

describe("search actions", () => {
	it("search.open goes to the search page, on /", () => {
		expect(action("search.open").command(emptyActionContext)).toEqual(
			NavigateCommand({ path: "/search" }),
		);
		expect(action("search.open").keybinding).toBe("/");
	});

	it("search.results and search.openResult navigate to the path in the context", () => {
		for (const id of ["search.results", "search.openResult"]) {
			expect(action(id).command(contextOf({ path: "/search?q=x" }))).toEqual(
				NavigateCommand({ path: "/search?q=x" }),
			);
			expect(action(id).command(emptyActionContext)).toBeNull();
		}
	});
});
