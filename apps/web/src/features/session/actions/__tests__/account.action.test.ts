import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { SetMeCommand } from "../../commands/set-me.command";
import { accountActions } from "../account.action";

const setName = accountActions.find((action) => action.id === "session.setName");

describe("session.setName", () => {
	it("changes the display name with the version it replaces", () => {
		expect(setName?.command(contextOf({ displayName: "Anna de Vries", version: "2" }))).toEqual(
			SetMeCommand({ displayName: "Anna de Vries", version: 2 }),
		);
	});

	it("creates nothing without a name and a version", () => {
		expect(setName?.command(emptyActionContext)).toBeNull();
	});
});
