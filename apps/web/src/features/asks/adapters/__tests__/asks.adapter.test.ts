import { describe, expect, it } from "vitest";
import type { HubApiClient } from "@/core/adapters/hub-api.adapter";
import { createAsksAdapter } from "../asks.adapter";

function adapterAnswering(status: number, body: unknown) {
	const get = () =>
		Promise.resolve(
			status < 400
				? { data: body, response: new Response(null, { status }) }
				: { error: body, response: new Response(JSON.stringify(body), { status }) },
		);
	return createAsksAdapter({ GET: get } as unknown as HubApiClient);
}

const problem = (status: number, code: string) => ({
	type: "about:blank",
	title: code,
	status,
	code,
});

describe("asks adapter", () => {
	it("reads what the ask carries", async () => {
		const adapter = adapterAnswering(200, { id: "ask_1", context: "Why", recommendation: "A" });
		expect(await adapter.getAskDetails("ask_1")).toMatchObject({
			context: "Why",
			recommendation: "A",
		});
	});

	it("is null for an ask that carries nothing", async () => {
		expect(await adapterAnswering(200, { id: "ask_1" }).getAskDetails("ask_1")).toBeNull();
	});

	it("is null for an ask you may not read (404), and rethrows other problems", async () => {
		expect(
			await adapterAnswering(404, problem(404, "not_found")).getAskDetails("ask_1"),
		).toBeNull();
		await expect(
			adapterAnswering(500, problem(500, "internal")).getAskDetails("ask_1"),
		).rejects.toThrow();
	});
});
