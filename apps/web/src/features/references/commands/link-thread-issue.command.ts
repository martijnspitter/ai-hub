import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { ILinearAdapter } from "../adapters/linear.adapter";

/**
 * operationId `link_thread_issue`: links a thread to a Linear issue (its key, `ENG-1234`). Nothing is predicted: the
 * issue joins the Overview with `thread.linked_item_changed`. The hub decides who may link and whether its connection
 * covers the issue's team.
 */
export const LinkThreadIssueCommand = defineCommand<
	{ readonly threadId: string; readonly issue: string },
	void
>("link_thread_issue", "remote");

export function createLinkThreadIssueHandler(
	adapter: ILinearAdapter,
): CommandHandler<ReturnType<typeof LinkThreadIssueCommand>> {
	return (command) =>
		adapter.linkIssue(command.payload.threadId, command.payload.issue, idempotencyKeyOf(command));
}
