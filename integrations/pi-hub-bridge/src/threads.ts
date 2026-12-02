import type { InboxItem, ThreadSession } from "./api/types.ts";
import { HubProblemError, type Page } from "./hub-client.ts";

// This pi session's threads (#83): the bridge delivers only items of threads bound to the session on the hub (a
// thread session, ADR-0006, that the bridge holds), and leaves every other thread to the agent's runner (hub
// daemon). A thread is bound when the session replies, posts or sends a DM in it, or with `/hub take`; `/hub
// release`, `/hub off` and the session's end give it back by ending its thread session, so the daemon's next
// wake-up for it starts a fresh session that rereads the thread. Holds are renewed while the bridge runs; one the
// bridge lost (another process took the thread) drops the thread from this session.

/** The part of HubClient the bindings use (a fake hub in tests). */
export interface ThreadSessionSource {
	listThreadSessions(threadId: string, signal?: AbortSignal): Promise<ThreadSession[]>;
	startThreadSession(
		start: { threadId: string; resumeId: string; holder: string; holdSeconds: number },
		signal?: AbortSignal,
	): Promise<ThreadSession>;
	holdThreadSession(
		sessionId: string,
		holder: string,
		holdSeconds: number,
		signal?: AbortSignal,
	): Promise<ThreadSession>;
	releaseThreadSession(
		sessionId: string,
		holder: string,
		state: "idle" | "ended",
		signal?: AbortSignal,
	): Promise<ThreadSession>;
	listUntakenInbox(limit: number, signal?: AbortSignal): Promise<Page<InboxItem>>;
}

/** Another process (hub daemon, another pi session) holds the thread's session: taking it would steal it. */
export class ThreadBusyError extends Error {
	readonly threadId: string;
	readonly holder: string | undefined;

	constructor(threadId: string, holder: string | undefined) {
		super(
			`thread ${threadId} is busy: ${holder ? `held by ${holder}` : "another process holds its session"}. Try again once it's released.`,
		);
		this.name = "ThreadBusyError";
		this.threadId = threadId;
		this.holder = holder;
	}
}

export interface SessionThreadsOptions {
	connect: () => ThreadSessionSource;
	/** This pi session's id: the thread sessions' resume id, and part of the holder. */
	piSessionId: () => string;
	host: string;
	holdSeconds?: number;
	now?: () => number;
}

export const defaultHoldSeconds = 120;
const waitingSample = 100;

/** The holder name the bridge holds this session's threads under. */
export function bridgeHolder(host: string, piSessionId: string): string {
	return `pi-bridge@${host}/${piSessionId}`;
}

/** Thread ids in what `hub reply|post|dm` (or hub_reply, hub_post, hub_dm) printed: the threads it wrote in. */
export function threadsWrittenIn(output: string): string[] {
	const ids = [
		...output.matchAll(/\bthread (msg_[0-9a-z]{26})\b/g),
		...output.matchAll(/"thread_id":\s*"(msg_[0-9a-z]{26})"/g),
	].map((m) => m[1] ?? "");
	return [...new Set(ids.filter((id) => id !== ""))];
}

export class SessionThreads {
	private readonly options: SessionThreadsOptions;
	/** Thread id → the id of its session the bridge holds. */
	private readonly bound = new Map<string, string>();
	private lastRenewed = 0;

	constructor(options: SessionThreadsOptions) {
		this.options = options;
	}

	get holder(): string {
		return bridgeHolder(this.options.host, this.options.piSessionId());
	}

	private get holdSeconds(): number {
		return this.options.holdSeconds ?? defaultHoldSeconds;
	}

	/** The threads bound to this session. */
	get threads(): string[] {
		return [...this.bound.keys()];
	}

	/**
	 * Binds the thread (any message id in it) to this session and returns the thread's id. It holds the thread's
	 * open session when that is this pi session's, and otherwise starts one (which ends the old one). Throws
	 * ThreadBusyError while another process holds the thread's session: it never steals one.
	 */
	async take(ref: string, signal?: AbortSignal): Promise<string> {
		const hub = this.options.connect();
		const known = this.bound.get(ref);
		if (known !== undefined) {
			await this.holdOrDrop(hub, ref, known, signal);
			if (this.bound.has(ref)) {
				return ref;
			}
		}
		const [open] = await hub.listThreadSessions(ref, signal);
		if (open?.holder && open.holder !== this.holder) {
			throw new ThreadBusyError(open.thread_id, open.holder);
		}
		let session: ThreadSession;
		try {
			session =
				open && open.harness === "pi" && open.resume_id === this.options.piSessionId()
					? await hub.holdThreadSession(open.id, this.holder, this.holdSeconds, signal)
					: await hub.startThreadSession(
							{
								threadId: ref,
								resumeId: this.options.piSessionId(),
								holder: this.holder,
								holdSeconds: this.holdSeconds,
							},
							signal,
						);
		} catch (err) {
			if (err instanceof HubProblemError && err.code === "thread_session_held") {
				throw new ThreadBusyError(open?.thread_id ?? ref, undefined);
			}
			throw err;
		}
		this.bound.set(session.thread_id, session.id);
		return session.thread_id;
	}

	/** Gives the thread back: ends its session, so the daemon starts a fresh one. False when it wasn't bound here. */
	async release(threadId: string, signal?: AbortSignal): Promise<boolean> {
		const sessionId = this.bound.get(threadId);
		if (sessionId === undefined) {
			return false;
		}
		this.bound.delete(threadId);
		await this.options
			.connect()
			.releaseThreadSession(sessionId, this.holder, "ended", signal)
			.catch(ignoreGone);
		return true;
	}

	/** Gives every thread back (/hub off, the session's end). */
	async releaseAll(): Promise<void> {
		for (const threadId of this.threads) {
			await this.release(threadId).catch(() => undefined);
		}
	}

	/**
	 * Renews the holds once a third of a hold has passed since the last renewal, and returns the threads it lost
	 * (their session ended, or another process holds it now). Other failures keep the thread: the next renewal
	 * tries again.
	 */
	async renewIfDue(signal?: AbortSignal): Promise<string[]> {
		const now = (this.options.now ?? Date.now)();
		if (this.bound.size === 0 || now - this.lastRenewed < (this.holdSeconds * 1000) / 3) {
			return [];
		}
		this.lastRenewed = now;
		const hub = this.options.connect();
		const lost: string[] = [];
		for (const [threadId, sessionId] of [...this.bound]) {
			if (!(await this.holdOrDrop(hub, threadId, sessionId, signal))) {
				lost.push(threadId);
			}
		}
		return lost;
	}

	/** How many threads have items nobody has taken on yet, outside this session: they wait for the daemon. */
	async waitingElsewhere(signal?: AbortSignal): Promise<number> {
		const page = await this.options.connect().listUntakenInbox(waitingSample, signal);
		const threads = new Set(page.data.map((item) => item.thread_id));
		for (const threadId of this.bound.keys()) {
			threads.delete(threadId);
		}
		return threads.size;
	}

	/** Holds the thread's session; false (and unbound) when the bridge lost it. */
	private async holdOrDrop(
		hub: ThreadSessionSource,
		threadId: string,
		sessionId: string,
		signal: AbortSignal | undefined,
	): Promise<boolean> {
		try {
			await hub.holdThreadSession(sessionId, this.holder, this.holdSeconds, signal);
			return true;
		} catch (err) {
			if (
				err instanceof HubProblemError &&
				["thread_session_ended", "thread_session_held", "thread_session_not_found"].includes(
					err.code,
				)
			) {
				this.bound.delete(threadId);
				return false;
			}
			throw err;
		}
	}
}

function ignoreGone(err: unknown): void {
	if (
		err instanceof HubProblemError &&
		["thread_session_ended", "thread_session_held", "thread_session_not_found"].includes(err.code)
	) {
		return;
	}
	throw err;
}
