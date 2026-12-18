import { defineAction } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { diffSplitPref, ToggleSectionCommand } from "@/core/commands/ui-prefs.command";
import { ChangeDiffViewCommand } from "../commands/change-diff-view.command";

/**
 * A diff on screen (the panel beside a thread, or its page, #443) publishes the context `diff` with `diffId` and, when
 * they apply: `nextFileHref` / `previousFileHref` (the files, in the tree's order), `nextHunkHref` / `previousHunkHref`,
 * `closeHref` (where `Esc` leads), `viewedPath` (the file the view is on), `showPath` (that file when it is collapsed and has content), `fullWidthHref`
 * (the panel only), `canSplit` and `modeHref` (the link that toggles the mode while `?mode=` decides it). The URL holds
 * where the person is (`?file=`, `?hunk=`), so moving is navigation (replacing the entry: it must not fill the history).
 */
export const diffActions = [
	defineAction({
		id: "diff.nextFile",
		group: "diff",
		label: "actions.diff.nextFile",
		where: "diff",
		keybinding: "j",
		command: ({ data }) =>
			data.nextFileHref ? NavigateCommand({ path: data.nextFileHref, replace: true }) : null,
	}),
	defineAction({
		id: "diff.previousFile",
		group: "diff",
		label: "actions.diff.previousFile",
		where: "diff",
		keybinding: "k",
		command: ({ data }) =>
			data.previousFileHref
				? NavigateCommand({ path: data.previousFileHref, replace: true })
				: null,
	}),
	defineAction({
		id: "diff.nextHunk",
		group: "diff",
		label: "actions.diff.nextHunk",
		where: "diff",
		keybinding: "n",
		command: ({ data }) =>
			data.nextHunkHref ? NavigateCommand({ path: data.nextHunkHref, replace: true }) : null,
	}),
	defineAction({
		id: "diff.previousHunk",
		group: "diff",
		label: "actions.diff.previousHunk",
		where: "diff",
		keybinding: "p",
		command: ({ data }) =>
			data.previousHunkHref
				? NavigateCommand({ path: data.previousHunkHref, replace: true })
				: null,
	}),
	// Unified or split, remembered in this browser. With `?mode=` in the URL the link decides, so the toggle follows it.
	defineAction({
		id: "diff.toggleMode",
		group: "diff",
		label: "actions.diff.toggleMode",
		where: "diff",
		keybinding: "v",
		command: ({ data }) => {
			if (data.modeHref) {
				return NavigateCommand({ path: data.modeHref, replace: true });
			}
			return data.canSplit === "true" ? ToggleSectionCommand({ section: diffSplitPref }) : null;
		},
	}),
	defineAction({
		id: "diff.expandCollapsed",
		group: "diff",
		label: "actions.diff.expandCollapsed",
		where: "diff",
		keybinding: "e",
		command: ({ data }) =>
			data.diffId && data.showPath
				? ChangeDiffViewCommand({
						diffId: data.diffId,
						change: { kind: "show", path: data.showPath },
					})
				: null,
	}),
	defineAction({
		id: "diff.markViewed",
		group: "diff",
		label: "actions.diff.markViewed",
		where: "diff",
		keybinding: "x",
		command: ({ data }) =>
			data.diffId && data.viewedPath
				? ChangeDiffViewCommand({
						diffId: data.diffId,
						change: { kind: "toggleViewed", path: data.viewedPath },
					})
				: null,
	}),
	// `⌘↵` is the composer's send, which works everywhere (`message.send`), so full width has a key of its own.
	defineAction({
		id: "diff.fullWidth",
		group: "diff",
		label: "actions.diff.fullWidth",
		where: "diff",
		keybinding: "f",
		command: ({ data }) =>
			data.fullWidthHref ? NavigateCommand({ path: data.fullWidthHref }) : null,
	}),
	// `Esc` leaves the diff: the panel closes (the thread stays), the page goes back to its thread.
	defineAction({
		id: "diff.close",
		group: "diff",
		label: "actions.diff.close",
		where: "diff",
		keybinding: "escape",
		command: ({ data }) => (data.closeHref ? NavigateCommand({ path: data.closeHref }) : null),
	}),
	// The card's button, and a link to a diff anywhere: opens `href` (the panel, or the page on a phone).
	defineAction({
		id: "diff.open",
		group: "diff",
		label: "actions.diff.open",
		where: "global",
		command: ({ data }) => (data.href ? NavigateCommand({ path: data.href }) : null),
	}),
];
