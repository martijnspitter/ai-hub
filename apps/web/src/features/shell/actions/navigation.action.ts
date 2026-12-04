import { defineAction } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";

/** Going to the app's main places, from anywhere. */
export const navigationActions = [
	defineAction({
		id: "nav.work",
		label: "actions.nav.work",
		where: "global",
		keybinding: "g w",
		command: () => NavigateCommand({ path: "/" }),
	}),
	defineAction({
		id: "nav.inbox",
		label: "actions.nav.inbox",
		where: "global",
		keybinding: "g i",
		command: () => NavigateCommand({ path: "/inbox" }),
	}),
	defineAction({
		id: "nav.agent",
		label: "actions.nav.agent",
		where: "global",
		keybinding: "g a",
		command: () => NavigateCommand({ path: "/agent" }),
	}),
	defineAction({
		id: "nav.agentSettings",
		label: "actions.nav.agentSettings",
		where: "global",
		keybinding: "g s",
		command: () => NavigateCommand({ path: "/agent/settings" }),
	}),
	defineAction({
		id: "nav.me",
		label: "actions.nav.me",
		where: "global",
		keybinding: "g m",
		command: () => NavigateCommand({ path: "/me" }),
	}),
	defineAction({
		id: "nav.channels",
		label: "actions.nav.channels",
		where: "global",
		keybinding: "g c",
		command: () => NavigateCommand({ path: "/channels" }),
	}),
	defineAction({
		id: "nav.newDirect",
		label: "actions.nav.newDirect",
		where: "global",
		keybinding: "g d",
		command: () => NavigateCommand({ path: "/direct" }),
	}),
];
