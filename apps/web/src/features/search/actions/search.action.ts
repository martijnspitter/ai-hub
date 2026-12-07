import { defineAction } from "@/core/actions/action";
import { CopyTextCommand } from "@/core/commands/copy-text.command";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";

/**
 * Search (#314, #403): a view of the command centre. `/` and `g /` open the command centre in it; each result offers
 * the actions below (`↵`, `⌘↵`, `⌘K`).
 */
export const searchActions = [
	defineAction({
		id: "search.open",
		label: "actions.search.open",
		where: "global",
		keybinding: "/",
		command: () => OpenCommandViewCommand({ view: "search" }),
	}),
	defineAction({
		id: "search.goTo",
		label: "actions.search.goTo",
		where: "global",
		keybinding: "g /",
		command: () => OpenCommandViewCommand({ view: "search" }),
	}),
	// `path` is the hit's thread with `?message=<id>`: the thread opens scrolled to the matching message.
	defineAction({
		id: "search.openResult",
		label: "actions.search.openResult",
		where: "global",
		command: ({ data }) => (data.path ? NavigateCommand({ path: data.path }) : null),
	}),
	// `path` is the same with `&panel=thread`: the thread opens behind the command centre, which stays on its results.
	defineAction({
		id: "search.openResultInPanel",
		label: "actions.search.openResultInPanel",
		where: "global",
		command: ({ data }) => (data.path ? NavigateCommand({ path: data.path }) : null),
	}),
	// `text` is the link to the message.
	defineAction({
		id: "search.copyLink",
		label: "actions.search.copyLink",
		where: "global",
		command: ({ data }) => (data.text ? CopyTextCommand({ text: data.text }) : null),
	}),
];
