import { defineAction } from "@/core/actions/action";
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
	// While the composer shows "Your reply answers …'s question" (#271): it publishes its draft `scope` and whether it
	// is `withoutAnswer` now. A draft command, like typing.
	defineAction({
		id: "message.toggleAnswer",
		group: "composer",
		label: "actions.message.toggleAnswer",
		where: "composer-ask",
		keybinding: "mod+alt+a",
		whileTyping: true,
		command: ({ data }) =>
			data.scope
				? ChangeDraftCommand({
						scope: data.scope,
						change: { withoutAnswer: data.withoutAnswer !== "true" },
					})
				: null,
	}),
];
