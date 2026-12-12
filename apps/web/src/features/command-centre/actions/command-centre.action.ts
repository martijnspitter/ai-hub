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
	// Drills into the view in the context (`view`), carrying the typed text over, or replacing it with `query`. A form view
	// acts on `param` (an extension's command).
	defineAction({
		id: "commandCentre.push",
		group: "app",
		label: "actions.commandCentre.push",
		where: "global",
		command: ({ data }) =>
			data.view
				? ChangeCommandCentreCommand({
						push: {
							view: data.view,
							...(data.query !== undefined ? { query: data.query } : {}),
							...(data.param !== undefined ? { param: data.param } : {}),
						},
					})
				: null,
	}),
	// Closes the command centre from a form view that ran its command (`reset`: the next opening starts at the root).
	defineAction({
		id: "commandCentre.close",
		group: "app",
		label: "actions.commandCentre.close",
		where: "command-form",
		command: () => ChangeCommandCentreCommand({ panel: null, reset: true }),
	}),
	// Back one view (#687): the back button of a form view; a list view's button and `Backspace` change the command centre.
	defineAction({
		id: "commandCentre.back",
		group: "app",
		label: "actions.commandCentre.back",
		where: "command-form",
		command: () => ChangeCommandCentreCommand({ back: true }),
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
