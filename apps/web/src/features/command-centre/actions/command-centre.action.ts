import { defineAction } from "@/core/actions/action";
import { ChangeCommandCentreCommand } from "../commands/change-command-centre.command";

export const commandCentreActions = [
	// `⌘K` opens the command centre (at its root, or in the view whose id is in the context: a link, a keybinding). While a
	// view is open it shows the actions of the highlighted item instead, as in Raycast.
	defineAction({
		id: "commandCentre.open",
		group: "app",
		label: "actions.commandCentre.open",
		where: "global",
		keybinding: "mod+k",
		whileTyping: true,
		command: ({ contexts, data }) =>
			contexts.includes("command-view")
				? ChangeCommandCentreCommand({ actions: true })
				: ChangeCommandCentreCommand({
						panel: "search",
						...(data.view ? { view: data.view } : {}),
						...(data.query ? { query: data.query } : {}),
					}),
	}),
	// Drills into the view in the context (`view`), carrying the typed text over, or replacing it with `query`.
	defineAction({
		id: "commandCentre.push",
		group: "app",
		label: "actions.commandCentre.push",
		where: "global",
		command: ({ data }) =>
			data.view
				? ChangeCommandCentreCommand({
						push: { view: data.view, ...(data.query !== undefined ? { query: data.query } : {}) },
					})
				: null,
	}),
	defineAction({
		id: "keyboardHelp.open",
		group: "app",
		label: "actions.keyboardHelp.open",
		where: "global",
		keybinding: "?",
		command: () => ChangeCommandCentreCommand({ panel: "help" }),
	}),
];
