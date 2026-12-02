import { hostname } from "node:os";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { ThreadSession } from "./api/types.ts";
import piHubBridge from "./index.ts";
import type { PiContext, PiExtensionApi, PiToolResultEvent } from "./pi-api.ts";
import { annaAgent, annaAgentMe } from "./test-fixtures.ts";
import { bridgeHolder } from "./threads.ts";

const piSession = "0199a6a2-3c4e-7d1f-8e2a-5b6c7d8e9f01";
const mine = "msg_01jd7k6n9fexbr5q2w8y3zt4ha";
const daemons = "msg_01jd7k6n9fexbr5q2w8y3zt4hb";
const holder = bridgeHolder(hostname(), piSession);

const json = (body: unknown, status = 200) =>
	new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

function session(id: string, threadId: string, patch: Partial<ThreadSession> = {}): ThreadSession {
	return {
		id,
		agent: annaAgent,
		thread_id: threadId,
		harness: "pi",
		resume_id: piSession,
		mode: "talk",
		state: "idle",
		holder,
		held_until: "2026-12-01T10:05:00Z",
		repo: null,
		runner_id: null,
		created_at: "2026-12-01T10:00:00Z",
		updated_at: "2026-12-01T10:00:00Z",
		...patch,
	};
}

/** A fake hub with a daemon holding one thread; it records every request as "METHOD path". */
function fakeHub() {
	const requests: string[] = [];
	const bodies: unknown[] = [];
	const fetchFn = (async (input: string | URL | Request, init?: RequestInit) => {
		const url = new URL(String(input));
		const path = url.pathname.replace(/^\/v1/, "");
		const method = init?.method ?? "GET";
		requests.push(`${method} ${path}${url.search}`);
		const body = init?.body ? JSON.parse(String(init.body)) : undefined;
		bodies.push(body);
		if (path === "/me") {
			return json(annaAgentMe);
		}
		if (path === "/inbox/next") {
			await new Promise((resolve) => setTimeout(resolve, 20));
			return new Response(null, { status: 204 });
		}
		if (path === "/inbox") {
			return json({ data: [], next_cursor: null });
		}
		if (path === "/thread-sessions" && method === "GET") {
			const data =
				url.searchParams.get("thread_id") === daemons
					? [session("ses_d", daemons, { holder: "hub-daemon@laptop/4711", resume_id: "x" })]
					: [];
			return json({ data, next_cursor: null });
		}
		if (path === "/thread-sessions") {
			const start = body as { thread_id: string };
			return json(session("ses_1", start.thread_id), 201);
		}
		if (path.startsWith("/thread-sessions/")) {
			return json(session("ses_1", mine));
		}
		return json({ title: "Not Found", code: "not_found" }, 404);
	}) as typeof fetch;
	return { requests, bodies, fetchFn };
}

function fakePi() {
	const handlers = new Map<string, (event: unknown, ctx: PiContext) => unknown>();
	let command: ((args: string, ctx: PiContext) => Promise<void>) | undefined;
	const notes: string[] = [];
	const ctx: PiContext = {
		ui: { notify: (message) => notes.push(message), setStatus: () => {} },
		hasUI: true,
		cwd: "/home/anna/acme/web-app",
		sessionManager: { getSessionId: () => piSession },
	};
	const pi = {
		on: (event: string, handler: (event: never, ctx: PiContext) => unknown) => {
			handlers.set(event, handler as (event: unknown, ctx: PiContext) => unknown);
			return () => {};
		},
		registerCommand: (_name: string, options: { handler: typeof command }) => {
			command = options.handler;
		},
		sendMessage: () => {},
		getSessionName: () => undefined,
		registerTool: () => {},
	} as unknown as PiExtensionApi;
	return {
		pi,
		ctx,
		notes,
		emit: async (event: string, payload: unknown) => handlers.get(event)?.(payload, ctx),
		hub: async (args: string) => command?.(args, ctx),
	};
}

async function eventually(check: () => void, timeoutMs = 2000): Promise<void> {
	const start = Date.now();
	for (;;) {
		try {
			check();
			return;
		} catch (err) {
			if (Date.now() - start > timeoutMs) {
				throw err;
			}
			await new Promise((resolve) => setTimeout(resolve, 10));
		}
	}
}

describe("the bridge in pi (#83)", () => {
	afterEach(() => {
		vi.unstubAllEnvs();
		vi.unstubAllGlobals();
	});

	it("takes only this session's threads: those it wrote in and those it took, never one the daemon holds", async () => {
		vi.stubEnv("HUB_SERVER", "http://hub.test");
		vi.stubEnv("HUB_TOKEN", "agent-test-token");
		vi.stubEnv("HUB_BRIDGE", "1");
		const { requests, bodies, fetchFn } = fakeHub();
		vi.stubGlobal("fetch", fetchFn);
		const { pi, notes, emit, hub } = fakePi();
		piHubBridge(pi);
		await emit("session_start", { reason: "startup" });

		const poll = `GET /inbox/next?wait=30&holder=${encodeURIComponent(holder)}`;
		await eventually(() => expect(requests).toContain(poll));
		expect(requests.some((r) => r.startsWith("GET /inbox/next") && !r.includes("holder="))).toBe(
			false,
		);

		// Replying from this session binds the thread to it.
		const replied: PiToolResultEvent = {
			toolName: "bash",
			input: { command: `HUB_HARNESS=pi hub reply ${mine} - <<'EOF'\n51\nEOF` },
			content: [{ type: "text", text: `Replied in thread ${mine} as Anna's agent (@anna/agent)` }],
			isError: false,
		};
		await emit("tool_result", replied);
		const start = requests.indexOf("POST /thread-sessions");
		expect(start).toBeGreaterThan(-1);
		expect(bodies[start]).toEqual({
			thread_id: mine,
			harness: "pi",
			resume_id: piSession,
			mode: "talk",
			holder,
			hold_seconds: 120,
		});
		// Reading isn't writing: no binding.
		await emit("tool_result", {
			toolName: "bash",
			input: { command: `hub read ${daemons}` },
			content: [{ type: "text", text: `thread ${daemons}` }],
			isError: false,
		});
		expect(requests.filter((r) => r === "POST /thread-sessions")).toHaveLength(1);

		// /hub take never steals a thread the daemon holds.
		await hub(`take ${daemons}`);
		expect(notes.at(-1)).toContain("held by hub-daemon@laptop/4711");
		expect(requests.filter((r) => r === "POST /thread-sessions")).toHaveLength(1);

		await hub("status");
		expect(notes.at(-1)).toContain(`Threads: this session's only: ${mine}`);

		// The session's end gives its threads back to the daemon.
		await emit("session_shutdown", {});
		expect(requests).toContain("POST /thread-sessions/ses_1/release");
		expect(bodies[requests.indexOf("POST /thread-sessions/ses_1/release")]).toEqual({
			holder,
			state: "ended",
		});
	});

	it("takes every thread with /hub on --all", async () => {
		vi.stubEnv("HUB_SERVER", "http://hub.test");
		vi.stubEnv("HUB_TOKEN", "agent-test-token");
		vi.stubEnv("HUB_BRIDGE", "");
		const { requests, fetchFn } = fakeHub();
		vi.stubGlobal("fetch", fetchFn);
		const { pi, emit, hub } = fakePi();
		piHubBridge(pi);
		await emit("session_start", { reason: "startup" });
		await hub("on --all");
		await eventually(() => expect(requests).toContain("GET /inbox/next?wait=30"));
		await emit("tool_result", {
			toolName: "hub_reply",
			input: {},
			content: [{ type: "text", text: `Replied in thread ${mine} as Anna's agent (@anna/agent)` }],
			isError: false,
		});
		expect(requests.filter((r) => r === "POST /thread-sessions")).toHaveLength(0);
		await emit("session_shutdown", {});
	});
});
