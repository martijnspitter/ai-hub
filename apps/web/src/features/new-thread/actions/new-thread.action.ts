import { defineAction } from "@/core/actions/action";
import { OpenCommandViewCommand } from "@/core/commands/open-command-view.command";
import { ChangeNewThreadCommand } from "../commands/change-new-thread.command";

const argPrefix = "arg.";

/** The arguments an action's context carries as `arg.<id>`, as the form keeps them. */
function argumentsOf(data: Readonly<Record<string, string>>): Record<string, string> {
	return Object.fromEntries(
		Object.entries(data)
			.filter(([key]) => key.startsWith(argPrefix))
			.map(([key, value]) => [key.slice(argPrefix.length), value]),
	);
}

/**
 * The New thread form of a channel (#769): a dialog over its list of threads. `newThread.open` (`C`, the header's button, a
 * command of `⌘K` while a channel is open and no thread) takes the channel's `channelName`, and for a command also its
 * `extensionId`, `commandId` and arguments (`arg.<id>`), so the form opens in "Run a command" with them filled in.
 * `newThread.chooseRepo` opens the repo picker for it (`repos.composer`), and `newThread.setRepo` is the picker's `↵`.
 */
export const newThreadActions = [
	defineAction({
		id: "newThread.open",
		group: "channel",
		label: "actions.newThread.open",
		where: "channel",
		keybinding: "c",
		command: ({ data }) =>
			data.channelName
				? ChangeNewThreadCommand({
						channel: data.channelName,
						change:
							data.extensionId && data.commandId
								? {
										open: true,
										mode: "command",
										extensionId: data.extensionId,
										commandId: data.commandId,
										values: argumentsOf(data),
										refusal: null,
										tried: false,
									}
								: { open: true },
					})
				: null,
	}),
	defineAction({
		id: "newThread.chooseRepo",
		group: "channel",
		label: "actions.newThread.chooseRepo",
		where: "new-thread",
		command: ({ data }) =>
			data.newThreadChannel ? OpenCommandViewCommand({ view: "repos.composer" }) : null,
	}),
	defineAction({
		id: "newThread.setRepo",
		group: "channel",
		label: "actions.newThread.setRepo",
		where: "global",
		command: ({ data }) =>
			data.channelName && data.repo !== undefined
				? ChangeNewThreadCommand({
						channel: data.channelName,
						change: { repo: data.repo, open: true, refusal: null },
					})
				: null,
	}),
];
