import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { navigationActions } from "../navigation.action";

const open = navigationActions.find((action) => action.id === "nav.open");

describe("nav.open", () => {
	it("navigates to the path in the context, which is what a link's click runs", () => {
		expect(open?.command(contextOf({ path: "/channels/dev" }))).toEqual(
			NavigateCommand({ path: "/channels/dev" }),
		);
	});

	it("replaces the current history entry when asked, for a link that only resolves to another path", () => {
		expect(open?.command(contextOf({ path: "/inbox", replace: "true" }))).toEqual(
			NavigateCommand({ path: "/inbox", replace: true }),
		);
	});

	it("creates nothing without a path (so the command centre doesn't list it)", () => {
		expect(open?.command(emptyActionContext)).toBeNull();
	});
});
