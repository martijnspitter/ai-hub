import { defineAction } from "@/core/actions/action";
import { CopyTextCommand } from "@/core/commands/copy-text.command";

/**
 * Copy as Markdown on a command's result card (#752, ADR-0038 amendment 2): the card's text version (`markdown`) on the
 * clipboard. Run again is the extensions' own `extensions.run` with the run's command, thread and arguments, and Reply to
 * an element the composer's `composer.quote`.
 */
export const commandRunsActions = [
	defineAction({
		id: "commandResult.copy",
		group: "extensions",
		label: "actions.commandResult.copy",
		where: "global",
		command: ({ data }) => (data.markdown ? CopyTextCommand({ text: data.markdown }) : null),
	}),
];
