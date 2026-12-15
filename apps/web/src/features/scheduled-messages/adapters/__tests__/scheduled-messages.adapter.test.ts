import { describe, expect, it } from "vitest";
import { createHubApiClient } from "@/core/adapters/hub-api.adapter";
import { createScheduledMessagesAdapter } from "../scheduled-messages.adapter";

interface Seen {
	readonly method: string;
	readonly url: string;
	readonly headers: Headers;
	readonly body: unknown;
}

/** An adapter over a hub that answers each request with the next of `answers`, and what it was asked. */
function adapterAnswering(...answers: unknown[]) {
	const seen: Seen[] = [];
	const client = createHubApiClient({
		baseUrl: "http://hub.test/v1",
		fetch: async (request) => {
			const text = await request.text();
			seen.push({
				method: request.method,
				url: new URL(request.url).pathname + new URL(request.url).search,
				headers: request.headers,
				body: text === "" ? null : JSON.parse(text),
			});
			return Response.json(answers.shift() ?? {});
		},
	});
	return { adapter: createScheduledMessagesAdapter(client), seen };
}

const api = (id: string, over: Record<string, unknown> = {}) => ({
	id,
	message_id: "msg_new",
	kind: "new_thread",
	state: "pending",
	channel_id: "spc_dev",
	thread_id: "msg_new",
	body: "Hello",
	send_at: "2026-12-17T08:00:00Z",
	version: 1,
	created_at: "2026-12-16T08:00:00Z",
	...over,
});

describe("scheduled messages adapter", () => {
	it("lists every page, the pending and the failed ones, and leaves out a state it does not know", async () => {
		const { adapter, seen } = adapterAnswering(
			{ data: [api("sch_1")], next_cursor: "c1" },
			{
				data: [
					api("sch_2", {
						kind: "reply",
						thread_id: "msg_t",
						state: "failed",
						failure: { code: "schedule_overdue", message: "Late" },
					}),
					api("sch_3", { state: "snoozed" }),
				],
				next_cursor: null,
			},
		);
		await expect(adapter.list()).resolves.toEqual([
			{
				id: "sch_1",
				spaceId: "spc_dev",
				threadId: null,
				body: "Hello",
				sendAt: "2026-12-17T08:00:00Z",
				version: 1,
				state: "pending",
				failure: null,
			},
			{
				id: "sch_2",
				spaceId: "spc_dev",
				threadId: "msg_t",
				body: "Hello",
				sendAt: "2026-12-17T08:00:00Z",
				version: 1,
				state: "failed",
				failure: { code: "schedule_overdue", message: "Late" },
			},
		]);
		expect(seen.map((s) => s.url)).toEqual([
			"/v1/scheduled-messages?limit=200",
			"/v1/scheduled-messages?limit=200&after=c1",
		]);
	});

	it("edits at the version it read, sending only what changed", async () => {
		const { adapter, seen } = adapterAnswering(api("sch_1", { version: 3 }), api("sch_1"));
		await adapter.edit({ id: "sch_1", version: 2, sendAt: "2026-12-18T09:00:00Z" }, "key-1");
		await adapter.edit({ id: "sch_1", version: 3, body: "New" }, "key-2");
		expect(seen).toMatchObject([
			{
				method: "PATCH",
				url: "/v1/scheduled-messages/sch_1",
				body: { send_at: "2026-12-18T09:00:00Z" },
			},
			{ method: "PATCH", body: { body: "New" } },
		]);
		expect(seen[0]?.headers.get("If-Match")).toBe('"2"');
		expect(seen[0]?.headers.get("Idempotency-Key")).toBe("key-1");
		expect(seen[1]?.headers.get("If-Match")).toBe('"3"');
	});

	it("cancels, and sends now with its own idempotency key", async () => {
		const { adapter, seen } = adapterAnswering(api("sch_1", { state: "cancelled", body: "" }), {
			id: "msg_new",
		});
		await adapter.cancel("sch_1");
		await adapter.sendNow("sch_1", "key-3");
		expect(seen).toMatchObject([
			{ method: "DELETE", url: "/v1/scheduled-messages/sch_1" },
			{ method: "POST", url: "/v1/scheduled-messages/sch_1/send" },
		]);
		expect(seen[1]?.headers.get("Idempotency-Key")).toBe("key-3");
	});
});
