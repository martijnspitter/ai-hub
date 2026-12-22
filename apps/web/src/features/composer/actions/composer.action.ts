import { defineAction } from "@/core/actions/action";
import { AppendToDraftCommand } from "../commands/append-to-draft.command";
import { ChangeDraftCommand } from "../commands/change-draft.command";
import { FormatDraftCommand } from "../commands/format-draft.command";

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
	// Formatting (ADR-0040 decision 6): one command, `FormatDraftCommand`, for the key, the toolbar's button and the command
	// centre. The editor handles the key itself while it has the focus and stops it there, so the binding does not run twice;
	// the binding is what `?` and `⌘K` show, and what runs it when the focus is elsewhere. The lists and the quote are `⌘⌥L`,
	// `⌘⌥O` and `⌘⌥Q`: letters, because digit chords are other keys on other layouts.
	defineAction({
		id: "composer.bold",
		group: "composer",
		label: "actions.composer.bold",
		where: "composer",
		keybinding: "mod+b",
		whileTyping: "composer",
		command: ({ data }) =>
			data.scope ? FormatDraftCommand({ scope: data.scope, kind: "bold" }) : null,
	}),
	defineAction({
		id: "composer.italic",
		group: "composer",
		label: "actions.composer.italic",
		where: "composer",
		keybinding: "mod+i",
		whileTyping: "composer",
		command: ({ data }) =>
			data.scope ? FormatDraftCommand({ scope: data.scope, kind: "italic" }) : null,
	}),
	defineAction({
		id: "composer.code",
		group: "composer",
		label: "actions.composer.code",
		where: "composer",
		keybinding: "mod+e",
		whileTyping: "composer",
		command: ({ data }) =>
			data.scope ? FormatDraftCommand({ scope: data.scope, kind: "code" }) : null,
	}),
	defineAction({
		id: "composer.strike",
		group: "composer",
		label: "actions.composer.strike",
		where: "composer",
		keybinding: "mod+shift+x",
		whileTyping: "composer",
		command: ({ data }) =>
			data.scope ? FormatDraftCommand({ scope: data.scope, kind: "strike" }) : null,
	}),
	defineAction({
		id: "composer.link",
		group: "composer",
		label: "actions.composer.link",
		where: "composer",
		keybinding: "mod+shift+k",
		whileTyping: "composer",
		command: ({ data }) =>
			data.scope ? FormatDraftCommand({ scope: data.scope, kind: "link" }) : null,
	}),
	defineAction({
		id: "composer.bulletList",
		group: "composer",
		label: "actions.composer.bulletList",
		where: "composer",
		keybinding: "mod+alt+l",
		whileTyping: "composer",
		command: ({ data }) =>
			data.scope ? FormatDraftCommand({ scope: data.scope, kind: "bulletList" }) : null,
	}),
	defineAction({
		id: "composer.orderedList",
		group: "composer",
		label: "actions.composer.orderedList",
		where: "composer",
		keybinding: "mod+alt+o",
		whileTyping: "composer",
		command: ({ data }) =>
			data.scope ? FormatDraftCommand({ scope: data.scope, kind: "orderedList" }) : null,
	}),
	defineAction({
		id: "composer.blockquote",
		group: "composer",
		label: "actions.composer.blockquote",
		where: "composer",
		keybinding: "mod+alt+q",
		whileTyping: "composer",
		command: ({ data }) =>
			data.scope ? FormatDraftCommand({ scope: data.scope, kind: "quote" }) : null,
	}),
	defineAction({
		id: "composer.codeBlock",
		group: "composer",
		label: "actions.composer.codeBlock",
		where: "composer",
		keybinding: "mod+alt+c",
		whileTyping: "composer",
		command: ({ data }) =>
			data.scope ? FormatDraftCommand({ scope: data.scope, kind: "codeBlock" }) : null,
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
