import { describe, expect, it } from "vitest";
import type { Message, ThreadSummary } from "@/features/channels";
import { SHOWN_THREADS, shownThreads } from "../shown-threads.mapper";

const author = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;

function thread(id: string, at: string, over: Partial<ThreadSummary> = {}): ThreadSummary {
	const root: Message = {
		id,
		threadId: id,
		channelId: "spc_dev",
		author,
		body: id,
		via: null,
		createdAt: at,
		version: 1,
	};
	return {
		id,
		channelId: "spc_dev",
		root,
		replyCount: 0,
		lastActivityAt: at,
		state: "open",
		nothingOpen: false,
		...over,
	};
}

const index = (all: readonly ThreadSummary[]) => Object.fromEntries(all.map((t) => [t.id, t]));
const ids = (list: readonly ThreadSummary[]) => list.map((t) => t.id);

// Latest activity first, as the threads projection keeps them.
const all = [
	thread("msg_7", "2026-12-01T17:00:00Z"),
	thread("msg_6", "2026-12-01T16:00:00Z", { state: "archived" }),
	thread("msg_5", "2026-12-01T15:00:00Z"),
	thread("msg_4", "2026-12-01T14:00:00Z", { state: "closed" }),
	thread("msg_3", "2026-12-01T13:00:00Z"),
	thread("msg_2", "2026-12-01T12:00:00Z"),
	thread("msg_1", "2026-12-01T11:00:00Z"),
	thread("msg_other", "2026-12-01T18:00:00Z", { channelId: "spc_ops" }),
];

describe("shownThreads (#553)", () => {
	it("shows five threads at most", () => {
		expect(SHOWN_THREADS).toBe(5);
	});

	it("without threads of your unit, shows the channel's most active, newest first, archived and other channels left out", () => {
		const shown = shownThreads("spc_dev", { kind: "active", ids: [] }, all, index(all));
		expect(ids(shown)).toEqual(["msg_7", "msg_5", "msg_4", "msg_3", "msg_2"]);
	});

	it("before the channel is read it falls back to the most active the store holds", () => {
		expect(ids(shownThreads("spc_dev", undefined, all, index(all)))).toEqual([
			"msg_7",
			"msg_5",
			"msg_4",
			"msg_3",
			"msg_2",
		]);
	});

	it("with threads of your unit, shows those in the order given, not the channel's latest", () => {
		const listed = { kind: "mine", ids: ["msg_1", "msg_5", "msg_6", "msg_gone"] } as const;
		expect(ids(shownThreads("spc_dev", listed, all, index(all)))).toEqual(["msg_1", "msg_5"]);
	});

	it("keeps a closed thread (it shows its mark) and caps your list at five", () => {
		const listed = {
			kind: "mine",
			ids: ["msg_4", "msg_1", "msg_2", "msg_3", "msg_5", "msg_7"],
		} as const;
		expect(ids(shownThreads("spc_dev", listed, all, index(all)))).toEqual([
			"msg_4",
			"msg_1",
			"msg_2",
			"msg_3",
			"msg_5",
		]);
	});
});
