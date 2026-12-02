import { afterEach, describe, expect, it } from "vitest";
import type { InboxItem, Me } from "./api/types.ts";
import { type BridgeStatus, HubBridge, type InboxSource } from "./bridge.ts";
import { HubProblemError, HubUnreachableError, type ThreadWithMessages } from "./hub-client.ts";
import {
	anna,
	annaAgentMe,
	bob,
	directThread,
	inboxItem,
	message,
	threadId,
} from "./test-fixtures.ts";

/** An in-memory hub: items wait until a poller takes them; a poll with nothing pending waits until one arrives. */
class FakeHub {
	readonly calls: string[] = [];
	private pending: InboxItem[] = [];
	private waiting: Array<() => void> = [];
	/** Errors thrown by the next getMe calls, in order. */
	meFailures: Error[] = [];
	/** Answers of the next getMe calls that don't fail, in order; then Anna's agent. */
	meAnswers: Me[] = [];
	threadFailure: Error | undefined;
	connects = 0;
	/** The holder each poll asked for (undefined: every thread). */
	readonly holders: Array<string | undefined> = [];

	push(...items: InboxItem[]): void {
		this.pending.push(...items);
		for (const wake of this.waiting.splice(0)) {
			wake();
		}
	}

	connect = (): InboxSource => {
		this.connects++;
		return {
			server: "http://hub.test",
			getMe: async () => {
				this.calls.push("get_me");
				const failure = this.meFailures.shift();
				if (failure) {
					throw failure;
				}
				return this.meAnswers.shift() ?? annaAgentMe;
			},
			nextInboxItem: async (_wait, signal, holder) => {
				this.holders.push(holder);
				while (this.pending.length === 0) {
					await new Promise<void>((resolve, reject) => {
						this.waiting.push(resolve);
						signal?.addEventListener("abort", () => reject(new Error("aborted")), { once: true });
					});
				}
				const item = this.pending.shift();
				this.calls.push(`next ${item?.id}`);
				return item;
			},
			ackInboxItem: async (id) => {
				this.calls.push(`ack ${id}`);
			},
			completeInboxItem: async (id) => {
				this.calls.push(`done ${id}`);
			},
			getThread: async (id): Promise<ThreadWithMessages> => {
				this.calls.push(`thread ${id}`);
				if (this.threadFailure) {
					throw this.threadFailure;
				}
				return directThread([message(id, anna, "root")]);
			},
		};
	};
}

async function eventually(check: () => void, timeoutMs = 1000): Promise<void> {
	const start = Date.now();
	for (;;) {
		try {
			check();
			return;
		} catch (err) {
			if (Date.now() - start > timeoutMs) {
				throw err;
			}
			await new Promise((resolve) => setTimeout(resolve, 1));
		}
	}
}

interface Harness {
	hub: FakeHub;
	bridge: HubBridge;
	delivered: Array<{ item: InboxItem; me: Me; thread: ThreadWithMessages | undefined }>;
	statuses: BridgeStatus[];
	warnings: string[];
	sleeps: number[];
}

const running: HubBridge[] = [];
afterEach(async () => {
	await Promise.all(running.splice(0).map((b) => b.stop()));
});

function startBridge(
	options: {
		deliver?: (item: InboxItem) => void;
		holder?: () => string | undefined;
		afterPoll?: () => Promise<void>;
	} = {},
): Harness {
	const hub = new FakeHub();
	const harness: Harness = {
		hub,
		bridge: undefined as never,
		delivered: [],
		statuses: [],
		warnings: [],
		sleeps: [],
	};
	harness.bridge = new HubBridge({
		connect: hub.connect,
		deliver: (delivery) => {
			options.deliver?.(delivery.item);
			harness.delivered.push(delivery);
		},
		onStatus: (status) => harness.statuses.push(status),
		onWarning: (warning) => harness.warnings.push(warning),
		sleep: async (ms) => {
			harness.sleeps.push(ms);
		},
		...(options.holder ? { holder: options.holder } : {}),
		...(options.afterPoll ? { afterPoll: options.afterPoll } : {}),
	});
	running.push(harness.bridge);
	return harness;
}

describe("HubBridge", () => {
	it("takes items one at a time: ack, read the thread, deliver, then mark done", async () => {
		const { hub, bridge, delivered } = startBridge();
		const first = inboxItem("inb_1", message("msg_1", anna, "first"));
		const second = inboxItem("inb_2", message("msg_2", bob, "second"));
		hub.push(first, second);
		bridge.start();

		await eventually(() => expect(delivered).toHaveLength(2));
		await eventually(() => expect(hub.calls).toContain("done inb_2"));
		expect(hub.calls).toEqual([
			"get_me",
			"next inb_1",
			"ack inb_1",
			`thread ${threadId}`,
			"done inb_1",
			"next inb_2",
			"ack inb_2",
			`thread ${threadId}`,
			"done inb_2",
		]);
		expect(delivered[0]?.item.id).toBe("inb_1");
		expect(delivered[0]?.me).toBe(annaAgentMe);
		expect(delivered[0]?.thread?.thread.id).toBeDefined();
		expect(bridge.status).toMatchObject({ state: "listening", delivered: 2, me: annaAgentMe });
	});

	it("polls for this session's threads only (its holder) and keeps them after every poll (#83)", async () => {
		let after = 0;
		let holder: string | undefined = "pi-bridge@laptop/0199a6a2";
		const { hub, bridge, delivered } = startBridge({
			holder: () => holder,
			afterPoll: async () => {
				after++;
				if (after === 1) {
					throw new Error("hub unreachable");
				}
			},
		});
		hub.push(inboxItem("inb_1", message("msg_1", anna, "mine")));
		bridge.start();
		await eventually(() => expect(delivered).toHaveLength(1));
		await eventually(() => expect(after).toBe(1));
		expect(hub.holders).toEqual(["pi-bridge@laptop/0199a6a2", "pi-bridge@laptop/0199a6a2"]);

		holder = undefined; // /hub on --all
		hub.push(inboxItem("inb_2", message("msg_2", anna, "any")));
		await eventually(() => expect(delivered).toHaveLength(2));
		expect(hub.holders.at(-1)).toBeUndefined();
		expect(after).toBe(2);
	});

	it("keeps waiting for new items while listening", async () => {
		const { hub, bridge, delivered } = startBridge();
		bridge.start();
		await eventually(() => expect(bridge.status.state).toBe("listening"));

		hub.push(inboxItem("inb_1", message("msg_1", anna, "later")));
		await eventually(() => expect(delivered).toHaveLength(1));
	});

	it("backs off while the hub is unreachable and reconnects when it's back", async () => {
		const { hub, bridge, statuses, sleeps } = startBridge();
		hub.meFailures = [
			new HubUnreachableError("http://hub.test", new Error("connection refused")),
			new HubUnreachableError("http://hub.test", new Error("connection refused")),
		];
		bridge.start();

		await eventually(() => expect(bridge.status.state).toBe("listening"));
		expect(sleeps).toEqual([1000, 2000]);
		expect(hub.connects).toBe(3);
		// One problem state across the retries, so the session is told once.
		expect([...new Set(statuses.map((s) => s.state))]).toEqual([
			"connecting",
			"unreachable",
			"listening",
		]);
		expect(bridge.status.problem).toBeUndefined();
	});

	it("shows 'needs an agent token' with the hint, and keeps retrying", async () => {
		const { hub, bridge, statuses } = startBridge();
		hub.meFailures = [
			new HubProblemError(
				401,
				"unauthenticated",
				"Unauthorized (unauthenticated)",
				"run `hub agent token`",
			),
		];
		bridge.start();

		await eventually(() => expect(bridge.status.state).toBe("listening"));
		const signedOut = statuses.find((s) => s.state === "no_agent_token");
		expect(signedOut?.problem).toBe("Unauthorized (unauthenticated). run `hub agent token`");
		expect(signedOut?.retryInMs).toBe(1000);
	});

	it("refuses its owner's person token: it acts only as the agent (ADR-0027)", async () => {
		const { hub, bridge, statuses, delivered } = startBridge();
		hub.meAnswers = [{ ...annaAgentMe, acting_as: anna }];
		hub.push(inboxItem("inb_1", message("msg_1", anna, "hi")));
		bridge.start();

		await eventually(() => expect(bridge.status.state).toBe("listening"));
		const refused = statuses.find((s) => s.state === "no_agent_token");
		expect(refused?.problem).toContain("a person token");
		expect(refused?.problem).toContain("hub agent token --name pi --out");
		expect(
			statuses
				.filter((s) => s.state === "listening")
				.every((s) => s.me?.acting_as.type === "agent"),
		).toBe(true);
		await eventually(() => expect(delivered).toHaveLength(1));
		// Nothing was taken from the inbox with the person token.
		expect(hub.calls.slice(0, 3)).toEqual(["get_me", "get_me", "next inb_1"]);
	});

	it("leaves an item it could not inject acked but not done, and carries on", async () => {
		const { hub, bridge, warnings, delivered } = startBridge({
			deliver: (item) => {
				if (item.id === "inb_1") {
					throw new Error("session is shutting down");
				}
			},
		});
		hub.push(
			inboxItem("inb_1", message("msg_1", anna, "lost")),
			inboxItem("inb_2", message("msg_2", anna, "ok")),
		);
		bridge.start();

		await eventually(() => expect(hub.calls).toContain("done inb_2"));
		expect(hub.calls).toContain("ack inb_1");
		expect(hub.calls).not.toContain("done inb_1");
		expect(warnings).toEqual(["could not deliver inb_1 to this session: session is shutting down"]);
		expect(delivered.map((d) => d.item.id)).toEqual(["inb_2"]);
		expect(bridge.status.delivered).toBe(1);
	});

	it("delivers without thread context when the thread can't be read", async () => {
		const { hub, bridge, delivered, warnings } = startBridge();
		hub.threadFailure = new Error("boom");
		hub.push(inboxItem("inb_1", message("msg_1", anna, "hi")));
		bridge.start();

		await eventually(() => expect(delivered).toHaveLength(1));
		expect(delivered[0]?.thread).toBeUndefined();
		expect(warnings).toEqual([`could not read thread ${threadId}: boom`]);
	});

	it("stops polling on stop() and reports off", async () => {
		const { hub, bridge, delivered } = startBridge();
		bridge.start();
		await eventually(() => expect(bridge.status.state).toBe("listening"));

		await bridge.stop();
		expect(bridge.running).toBe(false);
		expect(bridge.status.state).toBe("off");
		hub.push(inboxItem("inb_1", message("msg_1", anna, "after stop")));
		await new Promise((resolve) => setTimeout(resolve, 10));
		expect(delivered).toHaveLength(0);
	});
});
