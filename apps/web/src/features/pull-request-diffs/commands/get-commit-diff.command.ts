import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IPullRequestDiffsAdapter } from "../adapters/pull-request-diffs.adapter";
import type { GetPullRequestDiffPayload } from "./get-pull-request-diff.command";

/**
 * What opening a commit's diff needs (#850): the thread that references it, the link (`acme/web-app@4e1c9d2`, the
 * commit's URL, or its sha), and where the diff will open: as for a pull request.
 */
export type GetCommitDiffPayload = GetPullRequestDiffPayload;

/**
 * operationId `get_commit_diff` (#850): the diff of a commit the thread references, from the GitHub connection. Resolves
 * to the diff artifact's id; a commit never changes, so there are no versions and nothing is compared. The hub
 * decides: no connection, a commit the thread doesn't hold, one GitHub doesn't show, GitHub unreachable. The result is
 * opened by `withThenOpen` (`pull-request-diffs.feature.ts` says where).
 */
export const GetCommitDiffCommand = defineCommand<GetCommitDiffPayload, string>(
	"get_commit_diff",
	"remote",
);

export function createGetCommitDiffHandler(
	adapter: IPullRequestDiffsAdapter,
): CommandHandler<ReturnType<typeof GetCommitDiffCommand>> {
	return (command) =>
		adapter.getCommitDiff(
			command.payload.threadId,
			command.payload.link,
			idempotencyKeyOf(command),
		);
}
