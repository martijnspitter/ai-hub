import { defineAction } from "@/core/actions/action";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import { AppendToDraftCommand } from "../commands/append-to-draft.command";
import { ChangeDraftCommand } from "../commands/change-draft.command";

/**
 * While a composer is on screen it publishes its draft `scope` (the `composer` context): "Add someone" in the thread
 * panel starts a mention in it, which the composer then suggests people and agents for.
 */
export const composerActions = [
	defineAction({
		id: "composer.mention",
		group: "composer",
		label: "actions.composer.mention",
		where: "composer",
		command: ({ data }) =>
			data.scope ? AppendToDraftCommand({ scope: data.scope, text: "@", separator: " " }) : null,
	}),
	// Reply to an element of a command's result (#752): `quote`, already a Markdown quote, ends the draft.
	defineAction({
		id: "composer.quote",
		group: "composer",
		label: "actions.composer.quote",
		where: "composer",
		command: ({ data }) =>
			data.scope && data.quote
				? AppendToDraftCommand({ scope: data.scope, text: data.quote, separator: "\n\n" })
				: null,
	}),
	// The repo chip of a new thread in a channel (#522): the composer publishes `composerScope` and `composerRepo`.
	defineAction({
		id: "composer.chooseRepo",
		group: "composer",
		label: "actions.composer.chooseRepo",
		where: "composer-repo",
		keybinding: "mod+shift+g",
		whileTyping: true,
		command: ({ data }) =>
			data.composerScope ? OpenCommandViewCommand({ view: "repos.composer" }) : null,
	}),
	defineAction({
		id: "composer.setRepo",
		group: "composer",
		label: "actions.composer.setRepo",
		where: "global",
		command: ({ data }) =>
			data.scope && data.repo
				? ChangeDraftCommand({ scope: data.scope, change: { repo: data.repo } })
				: null,
	}),
];
