import { describe, expect, it } from "vitest";
import { emptyActionContext } from "@/core/actions/action";
import { ChangeDrawerCommand } from "@/core/commands/change-drawer.command";
import { drawerActions } from "../drawer.action";

const byId = (id: string) => drawerActions.find((action) => action.id === id);

describe("drawer actions", () => {
	it("open and close the drawer, only on a narrow screen", () => {
		expect(byId("drawer.open")?.where).toBe("narrow");
		expect(byId("drawer.open")?.command(emptyActionContext)).toEqual(
			ChangeDrawerCommand({ open: true }),
		);
		expect(byId("drawer.close")?.command(emptyActionContext)).toEqual(
			ChangeDrawerCommand({ open: false }),
		);
	});
});
