import { randomUUID } from "node:crypto";
import { apiVersion, bridgeVersion } from "./api/api-version.ts";
import type {
	Channel,
	DirectConversation,
	InboxItem,
	Me,
	Message,
	Problem,
	Thread,
	ThreadSession,
} from "./api/types.ts";
import { agentTokenHint } from "./credentials.ts";

// A small fetch client for the few operations the bridge needs (packages/api/openapi.yaml). Its agent token decides that
// every request acts as the person's own agent (ADR-0027); it records provenance like `HUB_HARNESS=pi hub …`.

export interface HubClientOptions {
	server: string;
	token: string;
	/** The session label, read on every request so a renamed pi session shows up in provenance. */
	sessionLabel: () => string;
	/**
	 * The message this session reacts to ($HUB_TRIGGER, set by hub daemon), sent as `Hub-Trigger` with every post so
	 * the hub's loop guard counts from it (#95).
	 */
	trigger?: string | undefined;
	/**
	 * The repo the session works in as a normalised remote ($HUB_REPO, set by hub daemon), sent as `Hub-Repo` with
	 * every request so what it posts says where it came from (#139).
	 */
	repo?: string | undefined;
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

/** A page of a list operation (`{data, next_cursor}`). */
export interface Page<T> {
	data: T[];
	next_cursor: string | null;
}

interface RequestOptions {
	signal?: AbortSignal | undefined;
	/** The JSON request body (POST). */
	body?: unknown;
	/** Send Hub-Trigger: only the operations that post a message take it. */
	withTrigger?: boolean;
}

export const harness = "pi";
const maxSessionLabelLength = 200;
const maxThreadPages = 10;

export class HubClient {
	readonly server: string;
	private readonly token: string;
	private readonly sessionLabel: () => string;
	private readonly trigger: string | undefined;
	private readonly repo: string | undefined;
	private readonly fetchFn: typeof fetch;

	constructor(options: HubClientOptions) {
		this.server = options.server;
		this.token = options.token;
		this.sessionLabel = options.sessionLabel;
		this.trigger = options.trigger;
		this.repo = options.repo;
		this.fetchFn = options.fetch ?? fetch;
	}

	/** get_me: the owner (user), their agent, and who this client acts as. */
	async getMe(signal?: AbortSignal): Promise<Me> {
		return (await this.request("GET", "/me", { signal })) as Me;
	}

	/**
	 * next_inbox_item: takes the oldest pending item and marks it delivered, waiting up to `waitSeconds` (long-poll).
	 * Returns undefined when nothing arrived. With `holder`, only items in threads whose session that holder holds.
	 */
	async nextInboxItem(
		waitSeconds: number,
		signal?: AbortSignal,
		holder?: string,
	): Promise<InboxItem | undefined> {
		const query = holder ? `&holder=${encodeURIComponent(holder)}` : "";
		const body = await this.request("GET", `/inbox/next?wait=${waitSeconds}${query}`, { signal });
		return body === undefined ? undefined : (body as InboxItem);
	}

	/** ack_inbox_item */
	async ackInboxItem(itemId: string, signal?: AbortSignal): Promise<InboxItem> {
		return (await this.request("POST", `/inbox/${encodeURIComponent(itemId)}/ack`, {
			signal,
		})) as InboxItem;
	}

	/** complete_inbox_item */
	async completeInboxItem(itemId: string, signal?: AbortSignal): Promise<InboxItem> {
		return (await this.request("POST", `/inbox/${encodeURIComponent(itemId)}/done`, {
			signal,
		})) as InboxItem;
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
			const body = (await this.request("GET", pagePath, { signal })) as {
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

	/** list_inbox: the open items, newest first. */
	async listInbox(limit: number, signal?: AbortSignal): Promise<Page<InboxItem>> {
		return (await this.request("GET", `/inbox?limit=${limit}`, { signal })) as Page<InboxItem>;
	}

	/** list_inbox: the items nobody has taken on yet (pending, or delivered and not acked), newest first. */
	async listUntakenInbox(limit: number, signal?: AbortSignal): Promise<Page<InboxItem>> {
		return (await this.request("GET", `/inbox?state=pending&state=delivered&limit=${limit}`, {
			signal,
		})) as Page<InboxItem>;
	}

	/** list_thread_sessions: the thread's open sessions of the agent. */
	async listThreadSessions(threadId: string, signal?: AbortSignal): Promise<ThreadSession[]> {
		const page = (await this.request(
			"GET",
			`/thread-sessions?thread_id=${encodeURIComponent(threadId)}`,
			{ signal },
		)) as Page<ThreadSession>;
		return page.data;
	}

	/** start_thread_session: binds a new session to the thread, held by `holder`; the thread's old session ends. */
	async startThreadSession(
		start: { threadId: string; resumeId: string; holder: string; holdSeconds: number },
		signal?: AbortSignal,
	): Promise<ThreadSession> {
		return (await this.request("POST", "/thread-sessions", {
			signal,
			body: {
				thread_id: start.threadId,
				harness,
				resume_id: start.resumeId,
				mode: "talk",
				holder: start.holder,
				hold_seconds: start.holdSeconds,
			},
		})) as ThreadSession;
	}

	/** hold_thread_session: takes or renews the hold. */
	async holdThreadSession(
		sessionId: string,
		holder: string,
		holdSeconds: number,
		signal?: AbortSignal,
	): Promise<ThreadSession> {
		return (await this.request("POST", `/thread-sessions/${encodeURIComponent(sessionId)}/hold`, {
			signal,
			body: { holder, state: "idle", hold_seconds: holdSeconds },
		})) as ThreadSession;
	}

	/** release_thread_session */
	async releaseThreadSession(
		sessionId: string,
		holder: string,
		state: "idle" | "ended",
		signal?: AbortSignal,
	): Promise<ThreadSession> {
		return (await this.request(
			"POST",
			`/thread-sessions/${encodeURIComponent(sessionId)}/release`,
			{ signal, body: { holder, state } },
		)) as ThreadSession;
	}

	/** get_channel, by name or `spc_…` id. */
	async getChannel(channel: string, signal?: AbortSignal): Promise<Channel> {
		return (await this.request("GET", `/channels/${encodeURIComponent(channel)}`, {
			signal,
		})) as Channel;
	}

	/** list_threads: a channel's threads, latest activity first. */
	async listThreads(
		channel: string,
		page: { limit: number; after?: string | undefined },
		signal?: AbortSignal,
	): Promise<Page<Thread>> {
		return (await this.request(
			"GET",
			`/channels/${encodeURIComponent(channel)}/threads${pageQuery(page)}`,
			{ signal },
		)) as Page<Thread>;
	}

	/** get_direct_conversation */
	async getDirectConversation(
		conversationId: string,
		signal?: AbortSignal,
	): Promise<DirectConversation> {
		return (await this.request("GET", `/conversations/${encodeURIComponent(conversationId)}`, {
			signal,
		})) as DirectConversation;
	}

	/** list_direct_conversation_threads: a direct conversation's threads, latest activity first. */
	async listDirectConversationThreads(
		conversationId: string,
		page: { limit: number; after?: string | undefined },
		signal?: AbortSignal,
	): Promise<Page<Thread>> {
		return (await this.request(
			"GET",
			`/conversations/${encodeURIComponent(conversationId)}/threads${pageQuery(page)}`,
			{ signal },
		)) as Page<Thread>;
	}

	/** post_message: starts a thread in a channel. */
	async postMessage(channel: string, body: string, signal?: AbortSignal): Promise<Message> {
		return (await this.request("POST", `/channels/${encodeURIComponent(channel)}/messages`, {
			signal,
			body: { body },
			withTrigger: true,
		})) as Message;
	}

	/** reply_to_thread */
	async replyToThread(threadId: string, body: string, signal?: AbortSignal): Promise<Message> {
		return (await this.request("POST", `/threads/${encodeURIComponent(threadId)}/replies`, {
			signal,
			body: { body },
			withTrigger: true,
		})) as Message;
	}

	/** create_direct_conversation: the conversation with exactly these handles, started if there is none. */
	async createDirectConversation(
		participants: string[],
		signal?: AbortSignal,
	): Promise<DirectConversation> {
		return (await this.request("POST", "/conversations", {
			signal,
			body: { participants },
		})) as DirectConversation;
	}

	/** post_direct_message: starts a thread in a direct conversation. */
	async postDirectMessage(
		conversationId: string,
		body: string,
		signal?: AbortSignal,
	): Promise<Message> {
		return (await this.request(
			"POST",
			`/conversations/${encodeURIComponent(conversationId)}/messages`,
			{ signal, body: { body }, withTrigger: true },
		)) as Message;
	}

	private async request(
		method: "GET" | "POST",
		path: string,
		{ signal, body, withTrigger = false }: RequestOptions = {},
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
			// An incompatible hub refuses the request (client_incompatible) before it runs (packages/api/AGENTS.md).
			"Hub-Client-Version": apiVersion,
			"User-Agent": `pi-hub-bridge/${bridgeVersion}`,
		};
		const label = this.sessionLabel().slice(0, maxSessionLabelLength);
		if (label) {
			headers["Hub-Session-Label"] = label;
		}
		if (this.repo) {
			headers["Hub-Repo"] = this.repo;
		}
		if (method === "POST") {
			headers["Idempotency-Key"] = randomUUID();
		}
		if (withTrigger && this.trigger) {
			headers["Hub-Trigger"] = this.trigger;
		}
		if (body !== undefined) {
			headers["Content-Type"] = "application/json";
		}
		let response: Response;
		try {
			response = await this.fetchFn(`${this.server}/v1${path}`, {
				method,
				headers,
				...(body !== undefined ? { body: JSON.stringify(body) } : {}),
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

function pageQuery({ limit, after }: { limit: number; after?: string | undefined }): string {
	return after ? `?limit=${limit}&after=${encodeURIComponent(after)}` : `?limit=${limit}`;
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
