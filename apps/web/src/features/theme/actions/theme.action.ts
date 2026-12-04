import { defineAction } from "@/core/actions/action";
import { CycleThemeCommand } from "../commands/cycle-theme.command";
import { SetThemeCommand } from "../commands/set-theme.command";

/** The look of the app, per browser: pick a theme (`preference`: system, light, dark, high-contrast) or cycle through them. */
export const themeActions = [
	defineAction({
		id: "theme.set",
		label: "actions.theme.set",
		where: "global",
		command: ({ data }) =>
			data.preference ? SetThemeCommand({ preference: data.preference }) : null,
	}),
	defineAction({
		id: "theme.cycle",
		label: "actions.theme.cycle",
		where: "global",
		keybinding: "g t",
		command: () => CycleThemeCommand(),
	}),
];
