import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { ChangeSelectionCommand } from "@/core/commands/change-selection.command";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { ToggleSectionCommand, ToggleStarCommand } from "@/core/commands/ui-prefs.command";
import { sidebarActions } from "../sidebar.action";

const byId = (id: string) => sidebarActions.find((action) => action.id === id);

describe("sidebar actions", () => {
	it("sidebar.toggleStar toggles the space in the context", () => {
		expect(byId("sidebar.toggleStar")?.command(contextOf({ spaceId: "spc_1" }))).toEqual(
			ToggleStarCommand({ spaceId: "spc_1" }),
		);
		expect(byId("sidebar.toggleStar")?.command(emptyActionContext)).toBeNull();
	});
	it("sidebar.toggleSection folds the section in the context", () => {
		expect(byId("sidebar.toggleSection")?.command(contextOf({ section: "swarms" }))).toEqual(
			ToggleSectionCommand({ section: "swarms" }),
		);
		expect(byId("sidebar.toggleSection")?.command(emptyActionContext)).toBeNull();
	});

	describe("the rows of the sidebar (#553)", () => {
		const context = contextOf({
			sidebarScope: "scope_1",
			sidebarIds: "spc_dev,msg_1,spc_ops",
			selectedId: "msg_1",
			openPath: "/channels/dev/threads/msg_1",
		});
		it("j and k move the selection through the rows, threads included", () => {
			expect(byId("sidebar.next")?.where).toBe("sidebar-row");
			expect(byId("sidebar.next")?.keybinding).toBe("j");
			expect(byId("sidebar.next")?.command(context)).toEqual(
				ChangeSelectionCommand({
					scope: "scope_1",
					move: "next",
					ids: ["spc_dev", "msg_1", "spc_ops"],
				}),
			);
			expect(byId("sidebar.previous")?.keybinding).toBe("k");
			expect(byId("sidebar.previous")?.command(context)).toEqual(
				ChangeSelectionCommand({
					scope: "scope_1",
					move: "previous",
					ids: ["spc_dev", "msg_1", "spc_ops"],
				}),
			);
			expect(byId("sidebar.next")?.command(emptyActionContext)).toBeNull();
		});
		it("↵ opens the selected row", () => {
			expect(byId("sidebar.open")?.command(context)).toEqual(
				NavigateCommand({ path: "/channels/dev/threads/msg_1" }),
			);
			expect(byId("sidebar.open")?.command(emptyActionContext)).toBeNull();
		});
	});
});
