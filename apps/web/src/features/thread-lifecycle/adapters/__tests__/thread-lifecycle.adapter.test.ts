import { describe, expect, it } from "vitest";
import type { HubApiClient } from "@/core/adapters/hub-api.adapter";
import { createThreadLifecycleAdapter } from "../thread-lifecycle.adapter";

function adapterAnswering(status: number, body: unknown) {
	const calls: { path: string; body: unknown }[] = [];
	const respond = (path: string, init: { body: unknown }) => {
		calls.push({ path, body: init.body });
		return Promise.resolve(
			status < 400
				? { data: body, response: new Response(null, { status }) }
				: { error: body, response: new Response(JSON.stringify(body), { status }) },
		);
	};
	const client = { POST: respond } as unknown as HubApiClient;
	return { adapter: createThreadLifecycleAdapter(client), calls };
}

const refused = {
	type: "about:blank",
	title: "Conflict",
	status: 409,
	code: "thread_has_open_asks",
	errors: [{ field: "ask_1", code: "open", detail: "Deploy to staging?" }],
};

describe("thread lifecycle adapter", () => {
	it("closes with open_asks refuse and resolves to no asks", async () => {
		const { adapter, calls } = adapterAnswering(200, {});
		expect(await adapter.closeThread("msg_1", false, "k")).toEqual([]);
		expect(calls).toEqual([{ path: "/threads/{thread_id}/close", body: { open_asks: "refuse" } }]);
	});

	it("close anyway sends cancel", async () => {
		const { adapter, calls } = adapterAnswering(200, {});
		await adapter.archiveThread("msg_1", true, "k");
		expect(calls).toEqual([
			{ path: "/threads/{thread_id}/archive", body: { open_asks: "cancel" } },
		]);
	});

	it("resolves to the asks a 409 thread_has_open_asks names", async () => {
		const { adapter } = adapterAnswering(409, refused);
		expect(await adapter.closeThread("msg_1", false, "k")).toEqual([
			{ askId: "ask_1", question: "Deploy to staging?" },
		]);
	});

	it("lets any other problem through", async () => {
		const { adapter } = adapterAnswering(403, { ...refused, status: 403, code: "forbidden" });
		await expect(adapter.closeThread("msg_1", false, "k")).rejects.toThrow("forbidden");
	});
});
