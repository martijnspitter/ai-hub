import { defineAction } from "@/core/actions/action";
import { CopyTextCommand } from "@/core/commands/copy-text.command";

/** `code.copy` puts a code block's code (`text`) on the clipboard. */
export const clipboardActions = [
	defineAction({
		id: "code.copy",
		group: "app",
		label: "actions.code.copy",
		where: "global",
		command: ({ data }) => (data.text ? CopyTextCommand({ text: data.text }) : null),
	}),
];
