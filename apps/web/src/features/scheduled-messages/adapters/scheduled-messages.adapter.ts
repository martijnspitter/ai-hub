import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { components } from "@/shared/api/schema.gen";
import type { EditScheduledInput, ScheduledMessage } from "../types/scheduled-message.types";

/**
 * What the scheduled-messages feature asks of the hub (#309). Holding a message for later is `post_message`,
 * `post_direct_message` and `reply_to_thread` with `send_at` (the messages feature's commands); this is the rest.
 */
export interface IScheduledMessagesAdapter {
	/** Your own scheduled messages, the pending and the failed ones (`list_scheduled_messages`, all pages). */
	list(): Promise<ScheduledMessage[]>;
	/** Changes the text and/or the time (`edit_scheduled_message`, `If-Match` the version read). */
	edit(input: EditScheduledInput, key: string): Promise<void>;
	/** Drops it, its text with it (`cancel_scheduled_message`). */
	cancel(id: string): Promise<void>;
	/** Posts it now, as you (`send_scheduled_message_now`). */
	sendNow(id: string, key: string): Promise<void>;
}

export const ScheduledMessagesAdapterToken = createToken<IScheduledMessagesAdapter>(
	"ScheduledMessagesAdapter",
);

/** The API's page size limit. */
const PAGE = 200;

type ApiScheduledMessage = components["schemas"]["ScheduledMessage"];

/** The ones that wait or failed; sent and cancelled ones are not in a list, and a state we don't know is left out. */
function toScheduledMessage(message: ApiScheduledMessage): ScheduledMessage | null {
	if (message.state !== "pending" && message.state !== "failed") {
		return null;
	}
	return {
		id: message.id,
		spaceId: message.channel_id,
		// A new thread's id is the id of its first message.
		threadId: message.kind === "reply" ? message.thread_id : null,
		body: message.body,
		sendAt: message.send_at,
		version: message.version,
		state: message.state,
		failure: message.failure
			? { code: message.failure.code, message: message.failure.message }
			: null,
	};
}

export function createScheduledMessagesAdapter(client: HubApiClient): IScheduledMessagesAdapter {
	return {
		async list() {
			const out: ScheduledMessage[] = [];
			let after: string | undefined;
			do {
				const page = await unwrap(
					client.GET("/scheduled-messages", {
						params: { query: { limit: PAGE, ...(after ? { after } : {}) } },
					}),
				);
				for (const message of page.data) {
					const known = toScheduledMessage(message);
					if (known) {
						out.push(known);
					}
				}
				after = page.next_cursor ?? undefined;
			} while (after);
			return out;
		},
		async edit({ id, version, body, sendAt }, key) {
			await unwrap(
				client.PATCH("/scheduled-messages/{scheduled_id}", {
					params: {
						path: { scheduled_id: id },
						header: { "If-Match": `"${version}"`, "Idempotency-Key": key },
					},
					body: { ...(body !== undefined ? { body } : {}), ...(sendAt ? { send_at: sendAt } : {}) },
				}),
			);
		},
		async cancel(id) {
			await unwrap(
				client.DELETE("/scheduled-messages/{scheduled_id}", {
					params: { path: { scheduled_id: id } },
				}),
			);
		},
		async sendNow(id, key) {
			await unwrap(
				client.POST("/scheduled-messages/{scheduled_id}/send", {
					params: { path: { scheduled_id: id }, header: { "Idempotency-Key": key } },
				}),
			);
		},
	};
}
