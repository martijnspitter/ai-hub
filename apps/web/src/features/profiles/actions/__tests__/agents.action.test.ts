import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { agentsActions } from "../agents.action";

const find = (id: string) => {
	const found = agentsActions.find((action) => action.id === id);
	if (!found) {
		throw new Error(id);
	}
	return found;
};

describe("the agents directory's actions", () => {
	it("filter and close the panel by navigating to the path they are given", () => {
		expect(find("agents.filter").command(contextOf({ path: "/agents?repo=x" }))).toEqual(
			NavigateCommand({ path: "/agents?repo=x" }),
		);
		expect(find("agents.panelClose").command(contextOf({ closePath: "/agents" }))).toEqual(
			NavigateCommand({ path: "/agents" }),
		);
		expect(find("agents.filter").command(emptyActionContext)).toBeNull();
		expect(find("agents.panelClose").command(emptyActionContext)).toBeNull();
	});
});
