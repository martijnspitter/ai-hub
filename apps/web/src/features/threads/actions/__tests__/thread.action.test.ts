import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { overviewPref, ToggleSectionCommand } from "@/core/commands/ui-prefs.command";
import { threadActions } from "../thread.action";

const find = (id: string) => {
	const found = threadActions.find((action) => action.id === id);
	if (!found) {
		throw new Error(id);
	}
	return found;
};
const moves = {
	previousPath: "/channels/dev/threads/a",
	nextPath: "/channels/dev/threads/c",
	firstPath: "/channels/dev/threads/a",
	lastPath: "/channels/dev/threads/d",
};

describe("the Overview", () => {
	it("] goes to the thread with its panel toggled", () => {
		expect(
			find("thread.overview").command(
				contextOf({ panelPath: "/channels/dev/threads/a?panel=overview" }),
			),
		).toEqual(NavigateCommand({ path: "/channels/dev/threads/a?panel=overview" }));
		expect(find("thread.overview").command(emptyActionContext)).toBeNull();
	});

	it("] hides or shows the panel beside the thread where there is room for it (xl)", () => {
		expect(
			find("thread.overview").command(
				contextOf({ panelPath: "/channels/dev/threads/a?panel=overview", panelWide: "true" }),
			),
		).toEqual(ToggleSectionCommand({ section: overviewPref }));
	});
});

describe("moving through the thread list", () => {
	it("j and k, g g and G navigate to where the open thread says they go", () => {
		expect(find("thread.next").command(contextOf(moves))).toEqual(
			NavigateCommand({ path: moves.nextPath }),
		);
		expect(find("thread.previous").command(contextOf(moves))).toEqual(
			NavigateCommand({ path: moves.previousPath }),
		);
		expect(find("thread.first").command(contextOf(moves))).toEqual(
			NavigateCommand({ path: moves.firstPath }),
		);
		expect(find("thread.last").command(contextOf(moves))).toEqual(
			NavigateCommand({ path: moves.lastPath }),
		);
	});

	it("do nothing where there is no such thread", () => {
		for (const id of ["thread.next", "thread.previous", "thread.first", "thread.last"]) {
			expect(find(id).command(emptyActionContext)).toBeNull();
		}
	});
});

describe("leaving a thread", () => {
	it("Esc leaves the thread, it doesn't close it", () => {
		expect(find("thread.leave").command(contextOf({ closePath: "/channels/dev" }))).toEqual(
			NavigateCommand({ path: "/channels/dev" }),
		);
	});
});
