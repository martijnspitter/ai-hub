import { defineAction } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";

/** Going to the app's main places, from anywhere. */
export const navigationActions = [
	// What a link, the command centre's places and a notification run: `path` is in the context's data; `replace` ("true")
	// takes the place of the current history entry (a link that resolves to another path, `/threads/$threadId`).
	defineAction({
		id: "nav.open",
		group: "navigation",
		label: "actions.nav.open",
		where: "global",
		command: ({ data }) =>
			data.path
				? NavigateCommand({
						path: data.path,
						...(data.replace === "true" ? { replace: true } : {}),
					})
				: null,
	}),
	defineAction({
		id: "nav.work",
		group: "navigation",
		label: "actions.nav.work",
		where: "global",
		keybinding: "g w",
		command: () => NavigateCommand({ path: "/" }),
	}),
	defineAction({
		id: "nav.inbox",
		group: "navigation",
		label: "actions.nav.inbox",
		where: "global",
		keybinding: "g i",
		command: () => NavigateCommand({ path: "/inbox" }),
	}),
	defineAction({
		id: "nav.sessions",
		group: "navigation",
		label: "actions.nav.sessions",
		where: "global",
		keybinding: "g x",
		command: () => NavigateCommand({ path: "/sessions" }),
	}),
	defineAction({
		id: "nav.me",
		group: "navigation",
		label: "actions.nav.me",
		where: "global",
		keybinding: "g a",
		command: () => NavigateCommand({ path: "/me" }),
	}),
	defineAction({
		id: "nav.swarms",
		group: "navigation",
		label: "actions.nav.swarms",
		where: "global",
		keybinding: "g r",
		command: () => NavigateCommand({ path: "/swarms" }),
	}),
	defineAction({
		id: "nav.agents",
		group: "navigation",
		label: "actions.nav.agents",
		where: "global",
		keybinding: "g p",
		command: () => NavigateCommand({ path: "/agents" }),
	}),
	defineAction({
		id: "nav.getStarted",
		group: "navigation",
		label: "actions.nav.getStarted",
		where: "global",
		command: () => NavigateCommand({ path: "/get-started" }),
	}),
];
