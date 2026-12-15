import { defineAction } from "@/core/actions/action";
import { withQuietFailure } from "@/core/commands/command";
import { thenOpenIf } from "@/core/commands/then-open";
import { NeedsThreadCommand } from "../commands/needs-thread.command";
import { runCommandOf } from "../commands/run-command.command";

/**
 * Running one of the person's extension commands (#668), from `⌘K`, its argument form or the composer's `/id`: the context
 * names the command (`extensionId`, `commandId`), the thread on screen (`threadId`) and its arguments (`arg.<id>`). A
 * command runs in a thread, so without one it says so instead, unless the context names a channel to start one in
 * (`spaceId` and the thread's `title`, #769: the New thread form); `open` then opens that thread. The commands themselves are catalog data, not actions: the
 * command centre lists them in its Extensions group and runs them through this.
 */
export const extensionsActions = [
	defineAction({
		id: "extensions.run",
		group: "extensions",
		label: "actions.extensions.run",
		where: "global",
		command: ({ data }) => {
			const run = runCommandOf(data);
			if (run === null) {
				return null;
			}
			if (run.payload.thread === "" && !run.payload.space) {
				return NeedsThreadCommand();
			}
			return thenOpenIf(data.open, data.form === "true" ? withQuietFailure(run) : run);
		},
	}),
];
