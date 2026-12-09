import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { ILinearAdapter } from "../adapters/linear.adapter";

/** operationId `unlink_thread_issue`: removes a thread's link to a Linear issue; the Overview drops it with `thread.issue_unlinked`. */
export const UnlinkThreadIssueCommand = defineCommand<
	{ readonly threadId: string; readonly issue: string },
	void
>("unlink_thread_issue", "remote");

export function createUnlinkThreadIssueHandler(
	adapter: ILinearAdapter,
): CommandHandler<ReturnType<typeof UnlinkThreadIssueCommand>> {
	return (command) =>
		adapter.unlinkIssue(command.payload.threadId, command.payload.issue, idempotencyKeyOf(command));
}
