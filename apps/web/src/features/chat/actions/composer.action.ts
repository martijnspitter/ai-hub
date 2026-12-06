import { defineAction } from "@/core/actions/action";
import { StartMentionCommand } from "../commands/start-mention.command";

/**
 * While a composer is on screen it publishes its draft `scope` (the `composer` context): "Add someone" in the thread
 * panel starts a mention in it, which the composer then suggests people and agents for.
 */
export const composerActions = [
	defineAction({
		id: "composer.mention",
		label: "actions.composer.mention",
		where: "composer",
		command: ({ data }) => (data.scope ? StartMentionCommand({ scope: data.scope }) : null),
	}),
];
