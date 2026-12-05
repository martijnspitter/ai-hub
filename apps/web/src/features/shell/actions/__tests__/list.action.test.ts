import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { ChangeSelectionCommand } from "@/core/commands/change-selection.command";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { listActions } from "../list.action";

const action = (id: string) => {
	const found = listActions.find((candidate) => candidate.id === id);
	if (!found) {
		throw new Error(id);
	}
	return found;
};
const context = contextOf({ listScope: "s1", listIds: "a,b,c", openPath: "/inbox/x" });

describe("list actions", () => {
	it.each([
		["list.next", "next"],
		["list.previous", "previous"],
		["list.first", "first"],
		["list.last", "last"],
	] as const)("%s moves the selection of the published list", (id, move) => {
		expect(action(id).command(context)).toEqual(
			ChangeSelectionCommand({ scope: "s1", move, ids: ["a", "b", "c"] }),
		);
	});

	it("opens the selected item's path", () => {
		expect(action("list.open").command(context)).toEqual(NavigateCommand({ path: "/inbox/x" }));
	});

	it("shows the selected item in the side panel when the list has one", () => {
		const withPreview = contextOf({
			listScope: "s1",
			listIds: "a",
			previewPath: "/agents?panel=agent%3Aa",
		});
		expect(action("list.preview").command(withPreview)).toEqual(
			NavigateCommand({ path: "/agents?panel=agent%3Aa" }),
		);
		expect(action("list.preview").command(context)).toBeNull();
	});

	it("creates nothing without a list or a selection", () => {
		expect(action("list.next").command(emptyActionContext)).toBeNull();
		expect(action("list.open").command(contextOf({ listScope: "s1", listIds: "a" }))).toBeNull();
	});
});
