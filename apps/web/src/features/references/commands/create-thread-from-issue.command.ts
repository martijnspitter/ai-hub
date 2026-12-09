import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { ILinearAdapter } from "../adapters/linear.adapter";

/**
 * Starts a thread in a channel from a Linear issue (#643): the issue's key is its first message, and the thread links
 * the issue. One intent, so one command (the two API calls are the adapter's); resolves to the new thread's id, which
 * the app opens, in the channel `channelName` (`withThenOpen`).
 */
export const CreateThreadFromIssueCommand = defineCommand<
	{ readonly channelId: string; readonly channelName: string; readonly issue: string },
	string
>("create_thread_from_issue", "remote");

export function createCreateThreadFromIssueHandler(
	adapter: ILinearAdapter,
): CommandHandler<ReturnType<typeof CreateThreadFromIssueCommand>> {
	return (command) =>
		adapter.createThreadFromIssue(
			command.payload.channelId,
			command.payload.issue,
			idempotencyKeyOf(command),
		);
}
