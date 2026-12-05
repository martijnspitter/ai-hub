import { defineAction } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";

/** Search (#314): the page, its results for a query, and a result opened at its matching message. */
export const searchActions = [
	defineAction({
		id: "search.open",
		label: "actions.search.open",
		where: "global",
		keybinding: "/",
		command: () => NavigateCommand({ path: "/search" }),
	}),
	// `path` is the search page with the query (`/search?q=…`): what Enter on the command centre's "Search messages" runs.
	defineAction({
		id: "search.results",
		label: "actions.search.results",
		where: "global",
		command: ({ data }) => (data.path ? NavigateCommand({ path: data.path }) : null),
	}),
	// `path` is the hit's thread with `?message=<id>`: the thread opens scrolled to the matching message.
	defineAction({
		id: "search.openResult",
		label: "actions.search.openResult",
		where: "global",
		command: ({ data }) => (data.path ? NavigateCommand({ path: data.path }) : null),
	}),
];
