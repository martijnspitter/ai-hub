import { defineAction } from "@/core/actions/action";
import { ChangeCommandCentreCommand } from "../commands/change-command-centre.command";

export const commandCentreActions = [
	defineAction({
		id: "commandCentre.open",
		label: "actions.commandCentre.open",
		where: "global",
		keybinding: "mod+k",
		whileTyping: true,
		command: () => ChangeCommandCentreCommand({ panel: "search" }),
	}),
	defineAction({
		id: "keyboardHelp.open",
		label: "actions.keyboardHelp.open",
		where: "global",
		keybinding: "?",
		command: () => ChangeCommandCentreCommand({ panel: "help" }),
	}),
];
