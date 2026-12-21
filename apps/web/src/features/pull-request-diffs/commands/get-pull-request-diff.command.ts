import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IPullRequestDiffsAdapter } from "../adapters/pull-request-diffs.adapter";

/** What opening a pull request's diff needs: the thread that references it, the link, and where the diff will open. */
export interface GetPullRequestDiffPayload {
	readonly threadId: string;
	/** The pull request as the thread's tag has it: `acme/web-app#812`. */
	readonly link: string;
	/** The thread's own path, where the panel opens; empty when unknown. */
	readonly threadPath: string;
	/** A phone: the diff opens on its own page, not in a panel. */
	readonly narrow: boolean;
}

/**
 * operationId `get_pull_request_diff` (#445): the diff of a pull request the thread references, from the GitHub
 * connection. Resolves to the diff artifact's id (the newest version); nothing is stored here, the diff view reads the
 * artifact and its content itself, and `artifact.posted` is what later adds a version. The hub decides: no connection,
 * a pull request the thread doesn't hold, one GitHub doesn't show, GitHub unreachable. The result is opened by
 * `withThenOpen` (`pull-request-diffs.feature.ts` says where).
 */
export const GetPullRequestDiffCommand = defineCommand<GetPullRequestDiffPayload, string>(
	"get_pull_request_diff",
	"remote",
);

export function createGetPullRequestDiffHandler(
	adapter: IPullRequestDiffsAdapter,
): CommandHandler<ReturnType<typeof GetPullRequestDiffCommand>> {
	return (command) =>
		adapter.getPullRequestDiff(
			command.payload.threadId,
			command.payload.link,
			idempotencyKeyOf(command),
		);
}
