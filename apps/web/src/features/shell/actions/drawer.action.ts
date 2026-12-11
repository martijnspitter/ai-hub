import { defineAction } from "@/core/actions/action";
import { ChangeDrawerCommand } from "@/core/commands/change-drawer.command";

/** On a narrow screen the sidebar is a drawer (docs/design/04 §10a): the ☰ button and `g m` open it, a choice closes it. */
export const drawerActions = [
	defineAction({
		id: "drawer.open",
		group: "navigation",
		label: "actions.drawer.open",
		where: "narrow",
		keybinding: "g m",
		command: () => ChangeDrawerCommand({ open: true }),
	}),
	defineAction({
		id: "drawer.close",
		group: "navigation",
		label: "actions.drawer.close",
		where: "global",
		command: () => ChangeDrawerCommand({ open: false }),
	}),
];
