import { defineAction } from "@/core/actions/action";
import { NavigateCommand } from "@/core/commands/navigate.command";
import { withThenOpen } from "@/core/commands/then-open";
import { OpenSettingsCommand } from "../commands/open-settings.command";

/**
 * Settings are their own place (#283): `⌘,` and `g s` open them, each section has a chord, and `Esc` (no field focused)
 * or "Back to app" returns to where you were. The Hub group's sections are for admins, except Repos and Commands, which everyone reads (admins change them); the page itself says no to others.
 */
export const settingsActions = [
	defineAction({
		id: "settings.profile",
		group: "navigation",
		label: "actions.settings.profile",
		where: "global",
		keybinding: "g s",
		command: () => withThenOpen(OpenSettingsCommand({ section: "profile" })),
	}),
	// What the profile menu runs.
	defineAction({
		id: "settings.open",
		group: "navigation",
		label: "actions.settings.open",
		where: "global",
		keybinding: "mod+,",
		whileTyping: true,
		command: () => withThenOpen(OpenSettingsCommand({ section: "profile" })),
	}),
	defineAction({
		id: "settings.appearance",
		group: "navigation",
		label: "actions.settings.appearance",
		where: "global",
		keybinding: "g l",
		command: () => withThenOpen(OpenSettingsCommand({ section: "appearance" })),
	}),
	defineAction({
		id: "settings.notifications",
		group: "navigation",
		label: "actions.settings.notifications",
		where: "global",
		keybinding: "g n",
		command: () => withThenOpen(OpenSettingsCommand({ section: "notifications" })),
	}),
	defineAction({
		id: "settings.agent",
		group: "navigation",
		label: "actions.settings.agent",
		where: "global",
		keybinding: "g e",
		command: () => withThenOpen(OpenSettingsCommand({ section: "agent" })),
	}),
	defineAction({
		id: "settings.repos",
		group: "navigation",
		label: "actions.settings.repos",
		where: "global",
		keybinding: "g h",
		command: () => withThenOpen(OpenSettingsCommand({ section: "repos" })),
	}),
	defineAction({
		id: "settings.commands",
		group: "navigation",
		label: "actions.settings.commands",
		where: "global",
		keybinding: "g f",
		command: () => withThenOpen(OpenSettingsCommand({ section: "commands" })),
	}),
	defineAction({
		id: "settings.org",
		group: "navigation",
		label: "actions.settings.org",
		where: "global",
		keybinding: "g j",
		command: () => withThenOpen(OpenSettingsCommand({ section: "org" })),
	}),
	defineAction({
		id: "settings.members",
		group: "navigation",
		label: "actions.settings.members",
		where: "global",
		keybinding: "g b",
		command: () => withThenOpen(OpenSettingsCommand({ section: "members" })),
	}),
	defineAction({
		id: "settings.connections",
		group: "navigation",
		label: "actions.settings.connections",
		where: "global",
		keybinding: "g k",
		command: () => withThenOpen(OpenSettingsCommand({ section: "connections" })),
	}),
	defineAction({
		id: "settings.about",
		group: "navigation",
		label: "actions.settings.about",
		where: "global",
		keybinding: "g o",
		command: () => withThenOpen(OpenSettingsCommand({ section: "about" })),
	}),
	defineAction({
		id: "settings.audit",
		group: "navigation",
		label: "actions.settings.audit",
		where: "global",
		keybinding: "g u",
		command: () => withThenOpen(OpenSettingsCommand({ section: "audit" })),
	}),
	// `returnTo` is published by the settings sidebar, so the key only exists while Settings is on screen.
	defineAction({
		id: "settings.back",
		group: "navigation",
		label: "actions.settings.back",
		where: "settings",
		keybinding: "escape",
		command: ({ data }) => NavigateCommand({ path: data.returnTo || "/" }),
	}),
];
