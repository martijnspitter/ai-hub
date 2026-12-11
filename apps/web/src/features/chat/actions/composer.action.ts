import { defineAction } from "@/core/actions/action";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import { ChangeDraftCommand } from "../commands/change-draft.command";
import { StartMentionCommand } from "../commands/start-mention.command";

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
		command: ({ data }) => (data.scope ? StartMentionCommand({ scope: data.scope }) : null),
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
