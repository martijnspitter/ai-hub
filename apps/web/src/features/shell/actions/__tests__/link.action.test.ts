import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { OpenLinkCommand } from "@/core/commands/open-link.command";
import { linkActions } from "../link.action";

const open = linkActions.find((action) => action.id === "link.open");

describe("link.open", () => {
	it("opens the url in the context, which is what a mentioned item's click runs", () => {
		const url = "https://github.com/acme/web-app/pull/12";
		expect(open?.command(contextOf({ url }))).toEqual(OpenLinkCommand({ url }));
	});

	it("creates nothing without a url", () => {
		expect(open?.command(emptyActionContext)).toBeNull();
	});
});
