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
		expect((await adapter.getAsk("ask_1")).details).toMatchObject({
			context: "Why",
			recommendation: "A",
		});
	});

	it("is null for an ask that carries nothing", async () => {
		expect(await adapterAnswering(200, { id: "ask_1" }).getAsk("ask_1")).toEqual({
			details: null,
			answerNote: null,
		});
	});

	it("reads the note the answer came with, where it is and who gave it (#734)", async () => {
		const adapter = adapterAnswering(200, {
			id: "ask_1",
			thread_id: "msg_root",
			state: "answered",
			answer: "B",
			answer_note: "and a couple more commands",
			answered_by: { id: "usr_anna", kind: "user", handle: "anna", display_name: "Anna" },
		});
		expect((await adapter.getAsk("ask_1")).answerNote).toEqual({
			note: "and a couple more commands",
			threadId: "msg_root",
			answeredBy: "usr_anna",
		});
		const without = adapterAnswering(200, {
			id: "ask_1",
			thread_id: "msg_root",
			answer_note: null,
		});
		expect((await without.getAsk("ask_1")).answerNote).toBeNull();
	});

	it("is null for an ask you may not read (404), and rethrows other problems", async () => {
		expect(await adapterAnswering(404, problem(404, "not_found")).getAsk("ask_1")).toEqual({
			details: null,
			answerNote: null,
		});
		await expect(adapterAnswering(500, problem(500, "internal")).getAsk("ask_1")).rejects.toThrow();
	});
});
