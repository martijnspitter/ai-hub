import { randomUUID } from "node:crypto";
import { apiVersion, bridgeVersion } from "./api/api-version.ts";
import type { InboxItem, Me, Message, Problem, Thread } from "./api/types.ts";
import { agentTokenHint } from "./credentials.ts";

// A small fetch client for the few operations the bridge needs (api/openapi.yaml). Its agent token decides that
// every request acts as the person's own agent (ADR-0027); it records provenance like `HUB_HARNESS=pi hub …`.

export interface HubClientOptions {
	server: string;
	token: string;
	/** The session label, read on every request so a renamed pi session shows up in provenance. */
	sessionLabel: () => string;
	fetch?: typeof fetch;
}

/** The hub answered with a problem (RFC 9457). */
export class HubProblemError extends Error {
	readonly status: number;
	readonly code: string;
	readonly hint: string;

	constructor(status: number, code: string, message: string, hint: string) {
		super(message);
		this.name = "HubProblemError";
		this.status = status;
		this.code = code;
		this.hint = hint;
	}
}

/** The hub could not be reached at all. */
export class HubUnreachableError extends Error {
	constructor(server: string, cause: unknown) {
		super(
			`cannot reach hub at ${server}: ${cause instanceof Error ? cause.message : String(cause)}`,
		);
		this.name = "HubUnreachableError";
	}
}

export interface ThreadWithMessages {
	thread: Thread;
	messages: Message[];
}

export const harness = "pi";
const maxSessionLabelLength = 200;
const maxThreadPages = 10;

export class HubClient {
	readonly server: string;
	private readonly token: string;
	private readonly sessionLabel: () => string;
	private readonly fetchFn: typeof fetch;

	constructor(options: HubClientOptions) {
		this.server = options.server;
		this.token = options.token;
		this.sessionLabel = options.sessionLabel;
		this.fetchFn = options.fetch ?? fetch;
	}

	/** get_me: the owner (user), their agent, and who this client acts as. */
	async getMe(signal?: AbortSignal): Promise<Me> {
		return (await this.request("GET", "/me", signal)) as Me;
	}

	/**
	 * next_inbox_item: takes the oldest pending item and marks it delivered, waiting up to `waitSeconds` (long-poll).
	 * Returns undefined when nothing arrived.
	 */
	async nextInboxItem(waitSeconds: number, signal?: AbortSignal): Promise<InboxItem | undefined> {
		const body = await this.request("GET", `/inbox/next?wait=${waitSeconds}`, signal);
		return body === undefined ? undefined : (body as InboxItem);
	}

	/** ack_inbox_item */
	async ackInboxItem(itemId: string, signal?: AbortSignal): Promise<InboxItem> {
		return (await this.request(
			"POST",
			`/inbox/${encodeURIComponent(itemId)}/ack`,
			signal,
		)) as InboxItem;
	}

	/** complete_inbox_item */
	async completeInboxItem(itemId: string, signal?: AbortSignal): Promise<InboxItem> {
		return (await this.request(
			"POST",
			`/inbox/${encodeURIComponent(itemId)}/done`,
			signal,
		)) as InboxItem;
	}

	/** get_thread, following next_cursor so the newest messages are included (bounded). */
	async getThread(threadId: string, signal?: AbortSignal): Promise<ThreadWithMessages> {
		const path = `/threads/${encodeURIComponent(threadId)}?limit=200`;
		let thread: Thread | undefined;
		const messages: Message[] = [];
		let cursor: string | null = null;
		for (let page = 0; page < maxThreadPages; page++) {
			const pagePath: string =
				cursor === null ? path : `${path}&after=${encodeURIComponent(cursor)}`;
			const body = (await this.request("GET", pagePath, signal)) as {
				thread: Thread;
				messages: Message[];
				next_cursor: string | null;
			};
			thread = body.thread;
			messages.push(...body.messages);
			cursor = body.next_cursor;
			if (cursor === null) {
				break;
			}
		}
		if (thread === undefined) {
			throw new Error(`thread ${threadId} returned no data`);
		}
		return { thread, messages };
	}

	private async request(
		method: "GET" | "POST",
		path: string,
		signal?: AbortSignal,
	): Promise<unknown> {
		if (!this.token) {
			throw new HubProblemError(
				401,
				"no_agent_token",
				`no agent token for ${this.server} (HUB_TOKEN or HUB_TOKEN_FILE)`,
				agentTokenHint,
			);
		}
		const headers: Record<string, string> = {
			Accept: "application/json",
			Authorization: `Bearer ${this.token}`,
			"Hub-Harness": harness,
			// An incompatible hub refuses the request (client_incompatible) before it runs (api/AGENTS.md).
			"Hub-Client-Version": apiVersion,
			"User-Agent": `pi-hub-bridge/${bridgeVersion}`,
		};
		const label = this.sessionLabel().slice(0, maxSessionLabelLength);
		if (label) {
			headers["Hub-Session-Label"] = label;
		}
		if (method === "POST") {
			headers["Idempotency-Key"] = randomUUID();
		}
		let response: Response;
		try {
			response = await this.fetchFn(`${this.server}/v1${path}`, {
				method,
				headers,
				...(signal ? { signal } : {}),
			});
		} catch (err) {
			if (signal?.aborted) {
				throw err;
			}
			throw new HubUnreachableError(this.server, err);
		}
		if (response.status === 204) {
			return undefined;
		}
		if (!response.ok) {
			throw await problemFrom(response);
		}
		return response.json();
	}
}

async function problemFrom(response: Response): Promise<HubProblemError> {
	let problem: Partial<Problem> = {};
	try {
		problem = (await response.json()) as Partial<Problem>;
	} catch {
		// Not a problem document (e.g. a proxy error page): fall back to the status.
	}
	const code = problem.code ?? `http_${response.status}`;
	const title = problem.title ?? response.statusText ?? "request failed";
	const message = problem.detail ? `${title} (${code}): ${problem.detail}` : `${title} (${code})`;
	return new HubProblemError(response.status, code, message, problem.hint ?? "");
}
