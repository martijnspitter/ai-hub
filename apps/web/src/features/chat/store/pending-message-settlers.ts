import type { Settler } from "@/core/middleware/settle.middleware";
import { pendingMessageSettled } from "./pending-messages.slice";

/**
 * A post's handler shows the message at once (its one dispatch); when the hub has answered, the message is settled:
 * given its posted id, or the problem. The idempotency key of the post is the pending message's `clientId`.
 */
const settlePost: Settler = (command, result) =>
	command.meta.idempotencyKey === undefined
		? null
		: pendingMessageSettled({
				clientId: command.meta.idempotencyKey,
				result: result.ok
					? { ok: true, messageId: result.value as string }
					: { ok: false, failure: result.failure },
			});

/** The commands that post a message, by type: pass to `createSettleMiddleware`. */
export const pendingMessageSettlers: Readonly<Record<string, Settler>> = {
	post_message: settlePost,
	post_direct_message: settlePost,
	reply_to_thread: settlePost,
};
