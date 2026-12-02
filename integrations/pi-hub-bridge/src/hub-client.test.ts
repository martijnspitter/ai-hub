import { describe, expect, it } from "vitest";
import { apiVersion, bridgeVersion } from "./api/api-version.ts";
import { HubClient, HubProblemError, HubUnreachableError } from "./hub-client.ts";
import { anna, annaAgentMe, directThread, inboxItem, message } from "./test-fixtures.ts";

interface Recorded {
	url: string;
	method: string;
	headers: Record<string, string>;
}

function fakeFetch(respond: (url: string) => Response | Error) {
	const calls: Recorded[] = [];
	const fetchFn = (async (input: string | URL | Request, init?: RequestInit) => {
		const url = String(input);
		calls.push({
			url,
			method: init?.method ?? "GET",
			headers: { ...(init?.headers as Record<string, string>) },
		});
		const result = respond(url);
		if (result instanceof Error) {
			throw result;
		}
		return result;
	}) as typeof fetch;
	return { calls, fetchFn };
}

const json = (body: unknown, status = 200) =>
	new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

function client(fetchFn: typeof fetch, token = "test-token") {
	return new HubClient({
		server: "http://hub.test",
		token,
		sessionLabel: () => "#67 bridge",
		fetch: fetchFn,
	});
}

describe("HubClient", () => {
	it("sends its agent token with pi provenance, and never asks to act as anyone", async () => {
		const { calls, fetchFn } = fakeFetch(() => json(annaAgentMe));
		await expect(client(fetchFn).getMe()).resolves.toEqual(annaAgentMe);
		expect(calls[0]?.url).toBe("http://hub.test/v1/me");
		expect(calls[0]?.headers).toMatchObject({
			Authorization: "Bearer test-token",
			"Hub-Harness": "pi",
			"Hub-Session-Label": "#67 bridge",
			"Hub-Client-Version": apiVersion,
			"User-Agent": `pi-hub-bridge/${bridgeVersion}`,
		});
		expect(calls[0]?.headers).not.toHaveProperty("Hub-Act-As");
	});

	it("long-polls next_inbox_item and returns undefined on 204", async () => {
		const { calls, fetchFn } = fakeFetch(() => new Response(null, { status: 204 }));
		await expect(client(fetchFn).nextInboxItem(30)).resolves.toBeUndefined();
		expect(calls[0]?.url).toBe("http://hub.test/v1/inbox/next?wait=30");
	});

	it("sends a fresh Idempotency-Key on every POST", async () => {
		const item = inboxItem("inb_1", message("msg_1", anna, "hi"));
		const { calls, fetchFn } = fakeFetch(() => json(item));
		const hub = client(fetchFn);
		await hub.ackInboxItem("inb_1");
		await hub.completeInboxItem("inb_1");
		expect(calls.map((c) => `${c.method} ${c.url}`)).toEqual([
			"POST http://hub.test/v1/inbox/inb_1/ack",
			"POST http://hub.test/v1/inbox/inb_1/done",
		]);
		const keys = calls.map((c) => c.headers["Idempotency-Key"]);
		expect(keys[0]).toBeTruthy();
		expect(keys[0]).not.toBe(keys[1]);
	});

	it("follows next_cursor when reading a thread", async () => {
		const first = message("msg_1", anna, "one");
		const second = message("msg_2", anna, "two");
		const { thread } = directThread([first, second]);
		const { calls, fetchFn } = fakeFetch((url) =>
			url.includes("after=")
				? json({ thread, messages: [second], next_cursor: null })
				: json({ thread, messages: [first], next_cursor: "c1" }),
		);
		const result = await client(fetchFn).getThread("msg_1");
		expect(result.messages.map((m) => m.id)).toEqual(["msg_1", "msg_2"]);
		expect(calls[1]?.url).toBe("http://hub.test/v1/threads/msg_1?limit=200&after=c1");
	});

	it("turns problem+json into HubProblemError with the hint", async () => {
		const { fetchFn } = fakeFetch(() =>
			json(
				{
					type: "about:blank",
					title: "Unauthorized",
					status: 401,
					code: "unauthenticated",
					hint: "run `hub login`",
				},
				401,
			),
		);
		const err = await client(fetchFn)
			.getMe()
			.catch((e: unknown) => e);
		expect(err).toBeInstanceOf(HubProblemError);
		expect(err).toMatchObject({ status: 401, code: "unauthenticated", hint: "run `hub login`" });
	});

	it("reports a network failure as unreachable", async () => {
		const { fetchFn } = fakeFetch(() => new TypeError("fetch failed"));
		await expect(client(fetchFn).getMe()).rejects.toBeInstanceOf(HubUnreachableError);
	});

	it("fails without an agent token, without calling the hub", async () => {
		const { calls, fetchFn } = fakeFetch(() => json(annaAgentMe));
		await expect(client(fetchFn, "").getMe()).rejects.toMatchObject({
			status: 401,
			code: "no_agent_token",
			hint: expect.stringContaining("hub agent token"),
		});
		expect(calls).toHaveLength(0);
	});
});
