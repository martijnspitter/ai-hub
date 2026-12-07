import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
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
});
