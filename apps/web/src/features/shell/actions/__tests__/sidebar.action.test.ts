import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { ChangePickerCommand } from "@/core/commands/change-picker.command";
import { ToggleSectionCommand, ToggleStarCommand } from "@/core/commands/sidebar.command";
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

describe("sidebar pickers", () => {
	it("opens the direct picker, the channels picker, and closes the open one", () => {
		expect(byId("picker.direct")?.command(emptyActionContext)).toEqual(
			ChangePickerCommand({ picker: "direct" }),
		);
		expect(byId("picker.channels")?.command(emptyActionContext)).toEqual(
			ChangePickerCommand({ picker: "channels" }),
		);
		expect(byId("picker.close")?.command(emptyActionContext)).toEqual(
			ChangePickerCommand({ picker: null }),
		);
	});
});
