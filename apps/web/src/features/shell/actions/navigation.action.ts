import { defineAction } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";

/** Going to the app's main places, from anywhere. */
export const navigationActions = [
	// What a link, the command centre's places and a notification run: `path` is in the context's data.
	defineAction({
		id: "nav.open",
		label: "actions.nav.open",
		where: "global",
		command: ({ data }) => (data.path ? NavigateCommand({ path: data.path }) : null),
	}),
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
	defineAction({
		id: "nav.swarms",
		label: "actions.nav.swarms",
		where: "global",
		keybinding: "g r",
		command: () => NavigateCommand({ path: "/swarms" }),
	}),
	defineAction({
		id: "nav.agents",
		label: "actions.nav.agents",
		where: "global",
		keybinding: "g p",
		command: () => NavigateCommand({ path: "/agents" }),
	}),
	defineAction({
		id: "nav.getStarted",
		label: "actions.nav.getStarted",
		where: "global",
		command: () => NavigateCommand({ path: "/get-started" }),
	}),
];
