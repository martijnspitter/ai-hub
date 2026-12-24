import { describe, expect, it } from "vitest";
import { createHubApiClient } from "@/core/adapters/hub-api.adapter";
import { createMessagesAdapter } from "../messages.adapter";

/** A messages adapter over a hub that answers 202 with a scheduled message, and what it was asked. */
function adapterRecording() {
	const seen: { url: string; body: unknown }[] = [];
	const client = createHubApiClient({
		baseUrl: "http://hub.test/v1",
		fetch: async (request) => {
			seen.push({ url: new URL(request.url).pathname, body: await request.json() });
			return Response.json({ id: "sch_1" }, { status: 202 });
		},
	});
	return { adapter: createMessagesAdapter(client), seen };
}

describe("messages adapter, send later (#309)", () => {
	it("sends `send_at` with a thread in a channel, in a direct conversation and with a reply, and resolves to the scheduled id", async () => {
		const { adapter, seen } = adapterRecording();
		const at = "2026-12-17T08:00:00Z";
		await expect(adapter.postMessage("spc_dev", "Hi", "k1", undefined, at)).resolves.toBe("sch_1");
		await adapter.postDirectMessage("dm_bob", "Hi", "k2", at);
		await adapter.replyToThread("msg_t", "Hi", "k3", undefined, at);
		expect(seen).toEqual([
			{ url: "/v1/channels/spc_dev/messages", body: { body: "Hi", send_at: at } },
			{ url: "/v1/conversations/dm_bob/messages", body: { body: "Hi", send_at: at } },
			{ url: "/v1/threads/msg_t/replies", body: { body: "Hi", send_at: at } },
		]);
	});

	it("sends `addressed` with a direct message only when it is for someone's agent (#833)", async () => {
		const { adapter, seen } = adapterRecording();
		await adapter.postDirectMessage("dm_bob", "Hi", "k1", undefined, ["anna/agent"]);
		await adapter.postDirectMessage("dm_bob", "Hi", "k2", undefined, []);
		expect(seen).toEqual([
			{ url: "/v1/conversations/dm_bob/messages", body: { body: "Hi", addressed: ["anna/agent"] } },
			{ url: "/v1/conversations/dm_bob/messages", body: { body: "Hi" } },
		]);
	});

	it("sends no `send_at` without one", async () => {
		const { adapter, seen } = adapterRecording();
		await adapter.postMessage("spc_dev", "Hi", "k1", "github.com/acme/api");
		await adapter.replyToThread("msg_t", "Hi", "k2", "ask_1");
		expect(seen).toEqual([
			{ url: "/v1/channels/spc_dev/messages", body: { body: "Hi", repo: "github.com/acme/api" } },
			{ url: "/v1/threads/msg_t/replies", body: { body: "Hi", answers_ask_id: "ask_1" } },
		]);
	});
});
