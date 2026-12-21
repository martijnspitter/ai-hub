import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";

/**
 * What the pull request diffs feature asks of the hub (#445, `get_pull_request_diff`): the diff of a pull request a
 * thread references, from the org's GitHub connection. The artifact it returns is read by the diffs feature.
 */
export interface IPullRequestDiffsAdapter {
	/**
	 * The pull request's diff as the thread keeps it: fetched the first time, the stored one (the newest version) after.
	 * Resolves to its artifact's id; a refusal (no connection, not referenced, not found, GitHub down) is a `HubApiProblem`.
	 */
	getPullRequestDiff(threadId: string, link: string, key: string): Promise<string>;
	/**
	 * A commit's diff as the thread keeps it (#850, `get_commit_diff`): fetched the first time, stored once (a commit never
	 * changes: no versions). Resolves to its artifact's id; a refusal (no connection, not referenced, not found, GitHub
	 * down) is a `HubApiProblem`.
	 */
	getCommitDiff(threadId: string, link: string, key: string): Promise<string>;
}

export const PullRequestDiffsAdapterToken =
	createToken<IPullRequestDiffsAdapter>("PullRequestDiffsAdapter");

export function createPullRequestDiffsAdapter(client: HubApiClient): IPullRequestDiffsAdapter {
	return {
		async getPullRequestDiff(threadId, link, key) {
			const detail = await unwrap(
				client.POST("/threads/{thread_id}/pull-request-diff", {
					params: { path: { thread_id: threadId }, header: { "Idempotency-Key": key } },
					body: { link },
				}),
			);
			return detail.artifact.id;
		},
		async getCommitDiff(threadId, link, key) {
			const detail = await unwrap(
				client.POST("/threads/{thread_id}/commit-diff", {
					params: { path: { thread_id: threadId }, header: { "Idempotency-Key": key } },
					body: { link },
				}),
			);
			return detail.artifact.id;
		},
	};
}
