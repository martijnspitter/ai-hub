import { describe, expect, it } from "vitest";
import type { Message, ThreadSummary } from "@/features/channels";
import { threadsNeedingYou, toChannelThreadRow } from "../channel-threads.mapper";

const author = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;

function thread(
	over: Partial<ThreadSummary> = {},
	body = "Fix the build\nmore detail",
): ThreadSummary {
	const root: Message = {
		id: "msg_1",
		threadId: "msg_1",
		channelId: "spc_dev",
		author,
		body,
		via: null,
		createdAt: "2026-12-01T10:00:00Z",
		version: 1,
	};
	return {
		id: "msg_1",
		channelId: "spc_dev",
		root,
		replyCount: 0,
		lastActivityAt: "2026-12-01T10:00:00Z",
		state: "open",
		nothingOpen: false,
		...over,
	};
}

const none = { unread: {}, needsYou: {}, working: {}, channelNotify: "normal" };

describe("toChannelThreadRow (#553)", () => {
	it("shows the first line as the title and nothing else for a quiet open thread", () => {
		expect(toChannelThreadRow(thread(), none)).toEqual({
			id: "msg_1",
			title: "Fix the build",
			unread: 0,
			dot: false,
			unreadLabel: null,
			working: false,
			closedLabel: null,
		});
	});

	it("counts open inbox items as unread", () => {
		const row = toChannelThreadRow(thread(), { ...none, unread: { msg_1: 3 } });
		expect(row.unread).toBe(3);
		expect(row.unreadLabel).toBe("3 unread");
		expect(row.dot).toBe(false);
	});

	it("a muted thread has no count, only a dot while a mention or ask needs you", () => {
		const muted = thread({ notify: "muted" });
		const marks = { ...none, unread: { msg_1: 3 } };
		expect(toChannelThreadRow(muted, marks)).toMatchObject({ unread: 0, dot: false });
		expect(toChannelThreadRow(muted, { ...marks, needsYou: { msg_1: true } })).toMatchObject({
			unread: 0,
			unreadLabel: null,
			dot: true,
		});
	});

	it("a thread in a muted channel is muted too, unless the thread says otherwise", () => {
		const marks = { ...none, channelNotify: "muted", unread: { msg_1: 2 } };
		expect(toChannelThreadRow(thread(), marks).unread).toBe(0);
		expect(toChannelThreadRow(thread({ notify: "following" }), marks).unread).toBe(2);
	});

	it("a followed thread counts like any other", () => {
		const row = toChannelThreadRow(thread({ notify: "following" }), {
			...none,
			unread: { msg_1: 1 },
		});
		expect(row.unread).toBe(1);
	});

	it("marks a thread where an agent works, and a closed one", () => {
		const row = toChannelThreadRow(thread({ state: "closed" }), {
			...none,
			working: { msg_1: true },
		});
		expect(row.working).toBe(true);
		expect(row.closedLabel).toBe("Closed");
	});
});

describe("threadsNeedingYou", () => {
	it("lists the threads with an open mention or ask, not those with replies only", () => {
		expect(
			threadsNeedingYou([
				{ kind: "reply", threadId: "msg_a" },
				{ kind: "mention", threadId: "msg_b" },
				{ kind: "ask", threadId: "msg_c" },
			]),
		).toEqual({ msg_b: true, msg_c: true });
	});
});
