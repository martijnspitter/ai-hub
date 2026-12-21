import { describe, expect, it } from "vitest";
import { contextOf } from "@/core/actions/action";
import { diffSplitPref } from "@/core/commands/ui-prefs.command";
import { diffActions } from "../diff.action";

const action = (id: string) => {
	const found = diffActions.find((candidate) => candidate.id === id);
	if (!found) {
		throw new Error(`no action ${id}`);
	}
	return found;
};

describe("the diff's actions", () => {
	it("apply in a diff, except opening one, which applies anywhere", () => {
		expect(diffActions.filter((a) => a.where !== "diff").map((a) => a.id)).toEqual(["diff.open"]);
	});

	it("move through files and hunks by navigating, replacing the history entry", () => {
		expect(action("diff.nextFile").command(contextOf({ nextFileHref: "/d?file=b" }))).toMatchObject(
			{
				type: "navigate",
				payload: { path: "/d?file=b", replace: true },
			},
		);
		expect(
			action("diff.previousFile").command(contextOf({ previousFileHref: "/d?file=a" })),
		).toMatchObject({
			payload: { path: "/d?file=a" },
		});
		expect(
			action("diff.nextHunk").command(contextOf({ nextHunkHref: "/d?file=a&hunk=1" })),
		).toMatchObject({
			payload: { path: "/d?file=a&hunk=1" },
		});
		expect(
			action("diff.previousHunk").command(contextOf({ previousHunkHref: "/d?hunk=0" })),
		).toMatchObject({
			payload: { path: "/d?hunk=0" },
		});
	});

	it("do nothing at the ends", () => {
		for (const id of ["diff.nextFile", "diff.previousFile", "diff.nextHunk", "diff.previousHunk"]) {
			expect(action(id).command(contextOf({}))).toBeNull();
		}
	});

	it("toggle the mode in this browser, or by link while ?mode= decides, and not where split has no room", () => {
		const toggle = action("diff.toggleMode");
		expect(toggle.command(contextOf({ canSplit: "true" }))).toMatchObject({
			type: "toggle_section",
			payload: { section: diffSplitPref },
		});
		expect(
			toggle.command(contextOf({ canSplit: "true", modeHref: "/d?mode=unified" })),
		).toMatchObject({
			type: "navigate",
			payload: { path: "/d?mode=unified" },
		});
		expect(toggle.command(contextOf({}))).toBeNull();
	});

	it("mark viewed changes this diff's local state", () => {
		expect(
			action("diff.markViewed").command(contextOf({ diffId: "art_1", viewedPath: "a.ts" })),
		).toMatchObject({
			type: "change_diff_view",
			payload: { diffId: "art_1", change: { kind: "toggleViewed", path: "a.ts" } },
		});
		expect(action("diff.markViewed").command(contextOf({ diffId: "art_1" }))).toBeNull();
	});

	it("escape leaves the diff: the panel closes, the page goes back to its thread", () => {
		expect(
			action("diff.close").command(contextOf({ closeHref: "/channels/dev/threads/t" })),
		).toMatchObject({
			payload: { path: "/channels/dev/threads/t" },
		});
		expect(action("diff.close").command(contextOf({}))).toBeNull();
	});

	it("escape closes the list of earlier versions while it is open, and leaves the diff alone (#849)", () => {
		expect(
			action("diff.close").command(
				contextOf({ closeHref: "/channels/dev/threads/t", comparePickerOpen: "true" }),
			),
		).toBeNull();
	});

	it("full width and open lead to the link they are given", () => {
		expect(
			action("diff.fullWidth").command(contextOf({ fullWidthHref: "/threads/t/diff/d" })),
		).toMatchObject({
			payload: { path: "/threads/t/diff/d" },
		});
		expect(action("diff.open").command(contextOf({ href: "/c/t?panel=diff%3Ad" }))).toMatchObject({
			payload: { path: "/c/t?panel=diff%3Ad" },
		});
		expect(action("diff.open").command(contextOf({}))).toBeNull();
	});
});
