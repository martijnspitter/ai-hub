import { describe, expect, it } from "vitest";
import { emptyActionContext } from "@/core/actions/action";
import { ReloadAppCommand } from "@/core/commands/reload-app.command";
import { appActions } from "../app.action";

describe("app.reload", () => {
	it("is the reload command, available everywhere and bound to no key", () => {
		const action = appActions.find((candidate) => candidate.id === "app.reload");
		expect(action?.command(emptyActionContext)).toEqual(ReloadAppCommand());
		expect(action?.where).toBe("global");
		expect(action?.keybinding).toBeUndefined();
	});
});
