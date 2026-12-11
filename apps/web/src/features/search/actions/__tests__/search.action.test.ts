import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { CopyTextCommand } from "@/core/commands/copy-text.command";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import { searchActions } from "../search.action";

const action = (id: string) => {
	const found = searchActions.find((candidate) => candidate.id === id);
	if (!found) {
		throw new Error(id);
	}
	return found;
};

describe("search actions", () => {
	it("search.open opens the command centre in the search view, on /; there is no second command for it", () => {
		expect(action("search.open").command(emptyActionContext)).toEqual(
			OpenCommandViewCommand({ view: "search" }),
		);
		expect(action("search.open").keybinding).toBe("/");
		expect(searchActions.some((candidate) => candidate.id === "search.goTo")).toBe(false);
	});

	it("opening a result navigates to the path in the context, and needs one", () => {
		for (const id of ["search.openResult", "search.openResultInPanel"]) {
			expect(action(id).command(contextOf({ path: "/channels/dev/threads/t?message=m" }))).toEqual(
				NavigateCommand({ path: "/channels/dev/threads/t?message=m" }),
			);
			expect(action(id).command(emptyActionContext)).toBeNull();
		}
	});

	it("search.copyLink copies the text in the context", () => {
		expect(action("search.copyLink").command(contextOf({ text: "https://hub/x" }))).toEqual(
			CopyTextCommand({ text: "https://hub/x" }),
		);
		expect(action("search.copyLink").command(emptyActionContext)).toBeNull();
	});
});
