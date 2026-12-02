import { describe, expect, it } from "vitest";
import type { InboxItem, ThreadSession } from "./api/types.ts";
import { HubProblemError, type Page } from "./hub-client.ts";
import { annaAgent, bob, inboxItem, message } from "./test-fixtures.ts";
import {
	bridgeHolder,
	SessionThreads,
	ThreadBusyError,
	type ThreadSessionSource,
	threadsWrittenIn,
} from "./threads.ts";

const piSession = "0199a6a2-3c4e-7d1f-8e2a-5b6c7d8e9f01";
const holder = bridgeHolder("laptop", piSession);
const threadA = "msg_01jd7k6n9fexbr5q2w8y3zt4ha";
const threadB = "msg_01jd7k6n9fexbr5q2w8y3zt4hb";

/** A fake hub's thread sessions: one open session per thread, held by whoever holds it. */
class FakeSessions implements ThreadSessionSource {
	readonly calls: string[] = [];
	readonly sessions = new Map<string, ThreadSession>();
	untaken: InboxItem[] = [];
	private next = 1;

	add(threadId: string, patch: Partial<ThreadSession>): ThreadSession {
		const s: ThreadSession = {
			id: `ses_${this.next++}`,
			agent: annaAgent,
			thread_id: threadId,
			harness: "pi",
			resume_id: "other",
			mode: "talk",
			state: "idle",
			holder: null,
			held_until: null,
			repo: null,
			runner_id: null,
			created_at: "2026-12-01T10:00:00Z",
			updated_at: "2026-12-01T10:00:00Z",
			...patch,
		};
		this.sessions.set(threadId, s);
		return s;
	}

	async listThreadSessions(threadId: string): Promise<ThreadSession[]> {
		this.calls.push(`list ${threadId}`);
		const s = this.sessions.get(threadId);
		return s && s.state !== "ended" ? [s] : [];
	}

	async startThreadSession(start: {
		threadId: string;
		resumeId: string;
		holder: string;
		holdSeconds: number;
	}): Promise<ThreadSession> {
		this.calls.push(
			`start ${start.threadId} ${start.resumeId} ${start.holder} ${start.holdSeconds}`,
		);
		const current = this.sessions.get(start.threadId);
		if (current?.holder && current.holder !== start.holder) {
			throw new HubProblemError(409, "thread_session_held", "held", "");
		}
		return this.add(start.threadId, { resume_id: start.resumeId, holder: start.holder });
	}

	async holdThreadSession(sessionId: string, by: string): Promise<ThreadSession> {
		this.calls.push(`hold ${sessionId}`);
		const s = [...this.sessions.values()].find((x) => x.id === sessionId);
		if (!s || s.state === "ended") {
			throw new HubProblemError(409, "thread_session_ended", "ended", "");
		}
		if (s.holder && s.holder !== by) {
			throw new HubProblemError(409, "thread_session_held", "held", "");
		}
		s.holder = by;
		return s;
	}

	async releaseThreadSession(sessionId: string, _by: string, state: "idle" | "ended") {
		this.calls.push(`release ${sessionId} ${state}`);
		const s = [...this.sessions.values()].find((x) => x.id === sessionId);
		if (!s) {
			throw new HubProblemError(404, "thread_session_not_found", "not found", "");
		}
		s.state = state;
		s.holder = null;
		return s;
	}

	async listUntakenInbox(): Promise<Page<InboxItem>> {
		return { data: this.untaken, next_cursor: null };
	}
}

function bindings(hub: FakeSessions, now = () => 0): SessionThreads {
	return new SessionThreads({
		connect: () => hub,
		piSessionId: () => piSession,
		host: "laptop",
		holdSeconds: 120,
		now,
	});
}

describe("threadsWrittenIn", () => {
	it("finds the threads hub reply, post and dm (and the hub_* tools) wrote in", () => {
		expect(threadsWrittenIn(`Replied in thread ${threadA} as Anna's agent`)).toEqual([threadA]);
		expect(
			threadsWrittenIn(
				`Posted to #dev as Anna's agent · thread ${threadA}\n  reply with: hub reply ${threadA} "…"`,
			),
		).toEqual([threadA]);
		expect(
			threadsWrittenIn(
				`Sent to Bob (@bob) as Anna's agent: conversation spc_1, thread ${threadB}.`,
			),
		).toEqual([threadB]);
		expect(threadsWrittenIn(`{"id":"msg_x","thread_id":"${threadA}"}`)).toEqual([threadA]);
		expect(threadsWrittenIn("Replied in thread msg_short")).toEqual([]);
	});
});

describe("SessionThreads", () => {
	it("binds a thread by starting a session this pi session holds, and only holds it again after that", async () => {
		const hub = new FakeSessions();
		const threads = bindings(hub);
		await expect(threads.take(threadA)).resolves.toBe(threadA);
		await threads.take(threadA);
		expect(hub.calls).toEqual([
			`list ${threadA}`,
			`start ${threadA} ${piSession} ${holder} 120`,
			"hold ses_1",
		]);
		expect(threads.threads).toEqual([threadA]);
	});

	it("takes back this pi session's own session of the thread instead of starting a new one", async () => {
		const hub = new FakeSessions();
		hub.add(threadA, { resume_id: piSession });
		await bindings(hub).take(threadA);
		expect(hub.calls).toEqual([`list ${threadA}`, "hold ses_1"]);
	});

	it("takes a thread from an idle daemon session (ending it), but never one another process holds", async () => {
		const hub = new FakeSessions();
		hub.add(threadA, { harness: "pi", resume_id: "daemon-session" });
		hub.add(threadB, { holder: "hub-daemon@laptop/4711-ab12cd34", state: "working" });
		const threads = bindings(hub);
		await threads.take(threadA);
		const busy = await threads.take(threadB).catch((e: unknown) => e);
		expect(busy).toBeInstanceOf(ThreadBusyError);
		expect((busy as Error).message).toContain("held by hub-daemon@laptop/4711-ab12cd34");
		expect(hub.calls.filter((c) => c.startsWith("start"))).toEqual([
			`start ${threadA} ${piSession} ${holder} 120`,
		]);
		expect(threads.threads).toEqual([threadA]);
	});

	it("reports a thread taken by another process between list and start as busy", async () => {
		const hub = new FakeSessions();
		hub.listThreadSessions = async () => [];
		hub.add(threadA, { holder: "hub-daemon@laptop/1" });
		await expect(bindings(hub).take(threadA)).rejects.toBeInstanceOf(ThreadBusyError);
	});

	it("gives threads back by ending their sessions", async () => {
		const hub = new FakeSessions();
		const threads = bindings(hub);
		await threads.take(threadA);
		await threads.take(threadB);
		await expect(threads.release(threadA)).resolves.toBe(true);
		await expect(threads.release(threadA)).resolves.toBe(false);
		await threads.releaseAll();
		expect(threads.threads).toEqual([]);
		expect(hub.calls.filter((c) => c.startsWith("release"))).toEqual([
			"release ses_1 ended",
			"release ses_2 ended",
		]);
	});

	it("renews holds once a third of a hold has passed, and drops threads it lost", async () => {
		const hub = new FakeSessions();
		let now = 0;
		const threads = bindings(hub, () => now);
		await threads.take(threadA);
		await threads.take(threadB);
		hub.calls.length = 0;

		now = 60_000;
		await expect(threads.renewIfDue()).resolves.toEqual([]);
		expect(hub.calls).toEqual(["hold ses_1", "hold ses_2"]);

		now = 70_000; // less than 40 s since the last renewal
		hub.calls.length = 0;
		await threads.renewIfDue();
		expect(hub.calls).toEqual([]);

		const b = hub.sessions.get(threadB);
		if (b) {
			b.holder = "hub-daemon@laptop/1"; // the bridge's hold expired and the daemon took the thread
		}
		now = 110_000;
		await expect(threads.renewIfDue()).resolves.toEqual([threadB]);
		expect(threads.threads).toEqual([threadA]);
	});

	it("counts the threads whose untaken items wait outside this session", async () => {
		const hub = new FakeSessions();
		const threads = bindings(hub);
		await threads.take(threadA);
		const inThread = (id: string, thread: string) => ({
			...inboxItem(id, message(id, bob, "hi")),
			thread_id: thread,
		});
		hub.untaken = [
			inThread("inb_1", threadA),
			inThread("inb_2", threadB),
			inThread("inb_3", threadB),
			inThread("inb_4", "msg_01jd7k6n9fexbr5q2w8y3zt4hc"),
		];
		await expect(threads.waitingElsewhere()).resolves.toBe(2);
	});
});
