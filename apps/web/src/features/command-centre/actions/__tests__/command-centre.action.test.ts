import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { ChangeCommandCentreCommand } from "../../commands/change-command-centre.command";
import { commandCentreActions } from "../command-centre.action";

const action = (id: string) => {
	const found = commandCentreActions.find((candidate) => candidate.id === id);
	if (!found) {
		throw new Error(id);
	}
	return found;
};

describe("command centre actions", () => {
	it("commandCentre.open opens at the root, or in the view and with the text the context names", () => {
		expect(action("commandCentre.open").command(emptyActionContext)).toEqual(
			ChangeCommandCentreCommand({ panel: "search" }),
		);
		expect(
			action("commandCentre.open").command(contextOf({ view: "search", query: "in:#dev" })),
		).toEqual(ChangeCommandCentreCommand({ panel: "search", view: "search", query: "in:#dev" }));
	});

	it("⌘K while a view is open shows the actions of its highlighted item instead", () => {
		expect(action("commandCentre.open").command({ contexts: ["command-view"], data: {} })).toEqual(
			ChangeCommandCentreCommand({ actions: true }),
		);
	});

	it("commandCentre.push drills into the view the context names, and needs one", () => {
		expect(action("commandCentre.push").command(contextOf({ view: "search", query: "x" }))).toEqual(
			ChangeCommandCentreCommand({ push: { view: "search", query: "x" } }),
		);
		expect(action("commandCentre.push").command(contextOf({ view: "search" }))).toEqual(
			ChangeCommandCentreCommand({ push: { view: "search" } }),
		);
		expect(action("commandCentre.push").command(emptyActionContext)).toBeNull();
	});

	it("commandCentre.push hands a form view its param, and commandCentre.close closes and resets", () => {
		expect(
			action("commandCentre.push").command(
				contextOf({ view: "extensions.arguments", query: "", param: "acme-flow/gate" }),
			),
		).toEqual(
			ChangeCommandCentreCommand({
				push: { view: "extensions.arguments", query: "", param: "acme-flow/gate" },
			}),
		);
		expect(action("commandCentre.close").command(emptyActionContext)).toEqual(
			ChangeCommandCentreCommand({ panel: null, reset: true }),
		);
	});

	it("commandCentre.back goes back one view (#687): a form view's back button", () => {
		expect(action("commandCentre.back").command(emptyActionContext)).toEqual(
			ChangeCommandCentreCommand({ back: true }),
		);
	});
});
