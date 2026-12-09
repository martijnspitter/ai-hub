import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";

export interface ILinearAdapter {
	/** Links the thread to a Linear issue by its key (`link_thread_issue`); the Overview follows `thread.linked_item_changed`. */
	linkIssue(threadId: string, issue: string, key: string): Promise<void>;
	/** Removes the link (`unlink_thread_issue`); it arrives as `thread.issue_unlinked`. */
	unlinkIssue(threadId: string, issue: string, key: string): Promise<void>;
	/**
	 * Starts a thread in a channel with the issue's key as its message (`post_message`) and links it (`link_thread_issue`):
	 * resolves to the new thread's id.
	 */
	createThreadFromIssue(channelId: string, issue: string, key: string): Promise<string>;
}

export const LinearAdapterToken = createToken<ILinearAdapter>("LinearAdapter");

export function createLinearAdapter(client: HubApiClient): ILinearAdapter {
	const link = async (threadId: string, issue: string, key: string) => {
		await unwrap(
			client.POST("/threads/{thread_id}/linear-issues", {
				params: { path: { thread_id: threadId }, header: { "Idempotency-Key": key } },
				body: { issue },
			}),
		);
	};
	return {
		linkIssue: link,
		async unlinkIssue(threadId, issue, key) {
			await unwrap(
				client.DELETE("/threads/{thread_id}/linear-issues/{issue_key}", {
					params: {
						path: { thread_id: threadId, issue_key: issue },
						header: { "Idempotency-Key": key },
					},
				}),
			);
		},
		async createThreadFromIssue(channelId, issue, key) {
			const posted = await unwrap(
				client.POST("/channels/{channel}/messages", {
					params: { path: { channel: channelId }, header: { "Idempotency-Key": key } },
					body: { body: issue },
				}),
			);
			await link(posted.id, issue, `${key}:link`);
			return posted.id;
		},
	};
}
