import type { InboxItem, Me } from "./api/types.ts";
import { agentTokenHint } from "./credentials.ts";
import { HubProblemError, HubUnreachableError, type ThreadWithMessages } from "./hub-client.ts";

// The poll loop, independent of pi: take one inbox item at a time with next_inbox_item (a long-poll, so two
// sessions of the same agent never take the same item), ack it, read its thread, hand it to `deliver`, then mark
// it done. Errors never escape: the loop shows them in its status and retries with backoff.

/** The part of HubClient the loop uses (a fake hub in tests). */
export interface InboxSource {
	readonly server: string;
	getMe(signal?: AbortSignal): Promise<Me>;
	nextInboxItem(
		waitSeconds: number,
		signal?: AbortSignal,
		holder?: string,
	): Promise<InboxItem | undefined>;
	ackInboxItem(itemId: string, signal?: AbortSignal): Promise<unknown>;
	completeInboxItem(itemId: string, signal?: AbortSignal): Promise<unknown>;
	getThread(threadId: string, signal?: AbortSignal): Promise<ThreadWithMessages>;
}

export type BridgeState =
	| "off"
	| "connecting"
	| "listening"
	| "no_agent_token"
	| "unreachable"
	| "failing";

export interface BridgeStatus {
	state: BridgeState;
	server: string | undefined;
	/** Who the bridge acts as and who its owner is, once connected. */
	me: Me | undefined;
	delivered: number;
	/** The last error, with its hint, while the loop is backing off. */
	problem: string | undefined;
	retryInMs: number | undefined;
}

export interface BridgeDeps {
	/** Builds a client from fresh credentials; called on every (re)connect, so a new token file takes effect. */
	connect: () => InboxSource;
	/** Injects the item into the conversation. Throwing leaves the item acked but not done. */
	deliver: (delivery: { item: InboxItem; me: Me; thread: ThreadWithMessages | undefined }) => void;
	/**
	 * Whose threads to take: items only of threads whose session this holder holds (this session's own, #83), or
	 * every thread when it returns undefined. Read on every poll.
	 */
	holder?: () => string | undefined;
	/** Runs after every poll (an item or none), e.g. to renew holds; a failure is reported as a warning. */
	afterPoll?: (signal: AbortSignal) => Promise<void>;
	onStatus?: (status: BridgeStatus) => void;
	/** A non-fatal problem with one item (thread, ack or done failed); the loop carries on. */
	onWarning?: (message: string) => void;
	sleep?: (ms: number, signal: AbortSignal) => Promise<void>;
	waitSeconds?: number;
	minBackoffMs?: number;
	maxBackoffMs?: number;
}

export const defaultWaitSeconds = 30;
const defaultMinBackoffMs = 1_000;
const defaultMaxBackoffMs = 60_000;

export class HubBridge {
	private readonly deps: BridgeDeps;
	private current: BridgeStatus = {
		state: "off",
		server: undefined,
		me: undefined,
		delivered: 0,
		problem: undefined,
		retryInMs: undefined,
	};
	private controller: AbortController | undefined;
	private loop: Promise<void> | undefined;

	constructor(deps: BridgeDeps) {
		this.deps = deps;
	}

	get status(): BridgeStatus {
		return { ...this.current };
	}

	get running(): boolean {
		return this.controller !== undefined;
	}

	start(): void {
		if (this.controller) {
			return;
		}
		const controller = new AbortController();
		this.controller = controller;
		this.update({ state: "connecting", problem: undefined, retryInMs: undefined });
		this.loop = this.run(controller.signal);
	}

	/** Stops polling; an item being delivered finishes first. Resolves once the loop has ended. */
	async stop(): Promise<void> {
		const controller = this.controller;
		if (!controller) {
			return;
		}
		this.controller = undefined;
		controller.abort();
		await this.loop;
		this.loop = undefined;
		this.update({ state: "off", problem: undefined, retryInMs: undefined });
	}

	private async run(signal: AbortSignal): Promise<void> {
		const minBackoff = this.deps.minBackoffMs ?? defaultMinBackoffMs;
		const maxBackoff = this.deps.maxBackoffMs ?? defaultMaxBackoffMs;
		const sleep = this.deps.sleep ?? abortableSleep;
		let backoff = minBackoff;
		let source: InboxSource | undefined;
		let me: Me | undefined;

		while (!signal.aborted) {
			try {
				if (source === undefined || me === undefined) {
					source = this.deps.connect();
					// While retrying, the state stays the problem's until the hub answers.
					this.update({ server: source.server });
					me = requireAgent(await source.getMe(signal));
					this.update({ state: "listening", me, problem: undefined, retryInMs: undefined });
				}
				const item = await source.nextInboxItem(
					this.deps.waitSeconds ?? defaultWaitSeconds,
					signal,
					this.deps.holder?.(),
				);
				backoff = minBackoff;
				if (item !== undefined) {
					await this.handle(source, me, item);
				}
				const afterPoll = this.deps.afterPoll;
				if (afterPoll) {
					await this.tryStep("keep this session's threads", () => afterPoll(signal));
				}
			} catch (err) {
				if (signal.aborted) {
					break;
				}
				source = undefined;
				me = undefined;
				this.update({ ...describeFailure(err), retryInMs: backoff });
				await sleep(backoff, signal);
				backoff = Math.min(backoff * 2, maxBackoff);
			}
		}
	}

	/** Once taken, an item is always delivered: ack, thread and done failures are reported but don't stop it. */
	private async handle(source: InboxSource, me: Me, item: InboxItem): Promise<void> {
		await this.tryStep(`ack ${item.id}`, () => source.ackInboxItem(item.id));
		let thread: ThreadWithMessages | undefined;
		await this.tryStep(`read thread ${item.thread_id}`, async () => {
			thread = await source.getThread(item.thread_id);
		});
		try {
			this.deps.deliver({ item, me, thread });
		} catch (err) {
			this.deps.onWarning?.(`could not deliver ${item.id} to this session: ${errorMessage(err)}`);
			return;
		}
		this.update({ delivered: this.current.delivered + 1 });
		await this.tryStep(`mark ${item.id} done`, () => source.completeInboxItem(item.id));
	}

	private async tryStep(what: string, step: () => Promise<unknown>): Promise<void> {
		try {
			await step();
		} catch (err) {
			this.deps.onWarning?.(`could not ${what}: ${errorMessage(err)}`);
		}
	}

	private update(patch: Partial<BridgeStatus>): void {
		this.current = { ...this.current, ...patch };
		this.deps.onStatus?.(this.status);
	}
}

/** The bridge acts only as the agent (ADR-0027): it refuses a token that acts as the owner. */
export function requireAgent(me: Me): Me {
	if (me.acting_as.type !== "agent") {
		throw new HubProblemError(
			403,
			"person_token",
			`the token is ${me.user.display_name}'s own (a person token): the bridge acts only as their agent, never as them`,
			agentTokenHint,
		);
	}
	return me;
}

function describeFailure(err: unknown): Pick<BridgeStatus, "state" | "problem"> {
	if (err instanceof HubUnreachableError) {
		return { state: "unreachable", problem: err.message };
	}
	if (err instanceof HubProblemError) {
		const problem = err.hint ? `${err.message}. ${err.hint}` : err.message;
		if (err.status === 401 || err.code === "person_token") {
			return { state: "no_agent_token", problem };
		}
		if (err.status >= 500) {
			return { state: "unreachable", problem };
		}
		return { state: "failing", problem };
	}
	return { state: "failing", problem: errorMessage(err) };
}

function errorMessage(err: unknown): string {
	return err instanceof Error ? err.message : String(err);
}

function abortableSleep(ms: number, signal: AbortSignal): Promise<void> {
	return new Promise((resolve) => {
		if (signal.aborted) {
			resolve();
			return;
		}
		const timer = setTimeout(done, ms);
		signal.addEventListener("abort", done, { once: true });
		function done() {
			clearTimeout(timer);
			signal.removeEventListener("abort", done);
			resolve();
		}
	});
}
