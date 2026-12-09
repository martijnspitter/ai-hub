import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { bootstrapReceived, type HubBootstrap, signedOut } from "@/core/store/session";
import type { Message, ThreadSummary } from "../../types/channel.types";
import {
	archivedThreadsLoaded,
	channelThreadsLoaded,
	olderThreadsLoaded,
	spaceThreadsLoaded,
	threadLoaded,
} from "../snapshots";
import {
	selectArchivedThreadsInChannel,
	selectLiveThreadsInChannel,
	selectOlderThreadsCursor,
	selectThread,
	selectThreadsInChannel,
	threadsReducer,
} from "../threads.slice";

const agent = {
	type: "agent",
	id: "agt_anna",
	handle: "anna/agent",
	display_name: "Anna's agent",
} as const;

let seq = 0;
function posted(
	messageId: string,
	threadId: string,
	at: string,
	spaceId = "spc_dev",
	body = "Hello",
): HubEvent {
	seq++;
	return {
		seq,
		id: `evt_${seq}`,
		type: "message.posted",
		occurred_at: at,
		actor: agent,
		via: { harness: "pi", label: "#26 web" },
		subject: `thread:${threadId}`,
		payload: {
			message_id: messageId,
			thread_id: threadId,
			space_id: spaceId,
			author_id: agent.id,
			body,
		},
	};
}

function message(id: string, at: string): Message {
	return {
		id,
		threadId: id,
		channelId: "spc_dev",
		author: agent,
		body: "Root",
		via: null,
		createdAt: at,
		version: 1,
	};
}

function summary(id: string, replyCount: number, lastActivityAt: string): ThreadSummary {
	return {
		id,
		channelId: "spc_dev",
		root: message(id, "2026-12-01T10:00:00Z"),
		replyCount,
		lastActivityAt,
		state: "open",
		nothingOpen: false,
	};
}

const loaded = (...threads: ThreadSummary[]) =>
	channelThreadsLoaded({
		channel: { id: "spc_dev", name: "dev", topic: "", isMember: true, memberCount: 1 },
		threads,
		nextCursor: null,
	});

const inDev = (state: ReturnType<typeof threadsReducer>) =>
	selectThreadsInChannel({ threads: state }, "spc_dev");

describe("threads slice", () => {
	it("pages back: the first page sets the older cursor once, older pages move it until none are left", () => {
		const cursor = (state: ReturnType<typeof threadsReducer>, spaceId = "spc_dev") =>
			selectOlderThreadsCursor({ threads: state }, spaceId);
		const first = (nextCursor: string | null) =>
			channelThreadsLoaded({
				channel: { id: "spc_dev", name: "dev", topic: "", isMember: true, memberCount: 1 },
				threads: [summary("msg_b", 0, "2026-12-01T10:20:00Z")],
				nextCursor,
			});
		const older = (nextCursor: string | null) =>
			olderThreadsLoaded({
				spaceId: "spc_dev",
				threads: [summary("msg_a", 0, "2026-12-01T10:00:00Z")],
				nextCursor,
			});

		expect(cursor(threadsReducer(undefined, { type: "init" }))).toBeUndefined();
		let state = threadsReducer(undefined, first("c1"));
		expect(cursor(state)).toBe("c1");
		state = threadsReducer(state, older("c2"));
		expect(inDev(state).map((thread) => thread.id)).toEqual(["msg_b", "msg_a"]);
		expect(cursor(state)).toBe("c2");
		// Reopening the channel loads the first page again; the pages already loaded stay counted.
		state = threadsReducer(state, first("c1"));
		expect(cursor(state)).toBe("c2");
		state = threadsReducer(state, older(null));
		expect(cursor(state)).toBeNull();

		const dm = threadsReducer(
			undefined,
			spaceThreadsLoaded({ spaceId: "spc_dm", threads: [], nextCursor: "d1" }),
		);
		expect(cursor(dm, "spc_dm")).toBe("d1");
		expect(cursor(threadsReducer(dm, signedOut()), "spc_dm")).toBeUndefined();
	});

	it("lists a channel's threads latest activity first", () => {
		const state = threadsReducer(
			undefined,
			loaded(
				summary("msg_a", 0, "2026-12-01T10:00:00Z"),
				summary("msg_b", 2, "2026-12-01T10:20:00Z"),
			),
		);

		expect(inDev(state).map((thread) => thread.id)).toEqual(["msg_b", "msg_a"]);
		expect(selectThreadsInChannel({ threads: state }, "spc_other")).toEqual([]);
	});

	it("adds new threads and counts replies from message.posted, moving them to the top", () => {
		let state = threadsReducer(
			undefined,
			loaded(
				summary("msg_a", 1, "2026-12-01T10:10:00Z"),
				summary("msg_b", 0, "2026-12-01T10:20:00Z"),
			),
		);
		state = threadsReducer(
			state,
			eventsReceived([
				posted("msg_c", "msg_c", "2026-12-01T10:30:00.000001Z", "spc_dev", "New thread"),
				posted("msg_r", "msg_a", "2026-12-01T10:30:00.000002Z"),
			]),
		);

		expect(inDev(state).map((thread) => [thread.id, thread.replyCount])).toEqual([
			["msg_a", 2],
			["msg_c", 0],
			["msg_b", 0],
		]);
		expect(selectThread({ threads: state }, "msg_c")?.root).toEqual({
			id: "msg_c",
			threadId: "msg_c",
			channelId: "spc_dev",
			author: agent,
			body: "New thread",
			via: { harness: "pi", label: "#26 web" },
			createdAt: "2026-12-01T10:30:00.000001Z",
			version: 1,
		});
	});

	it("counts a reply once, even when delivered twice or already in the snapshot", () => {
		const reply = posted("msg_r", "msg_a", "2026-12-01T10:10:00Z");
		let state = threadsReducer(undefined, loaded(summary("msg_a", 1, "2026-12-01T10:10:00Z")));
		state = threadsReducer(state, eventsReceived([reply]));
		state = threadsReducer(
			state,
			eventsReceived([posted("msg_s", "msg_a", "2026-12-01T10:11:00Z")]),
		);
		state = threadsReducer(
			state,
			eventsReceived([posted("msg_s", "msg_a", "2026-12-01T10:11:00Z")]),
		);

		expect(selectThread({ threads: state }, "msg_a")?.replyCount).toBe(2);
	});

	it("ignores replies to threads it doesn't know, and keeps events newer than a late snapshot", () => {
		let state = threadsReducer(
			undefined,
			eventsReceived([posted("msg_r", "msg_unknown", "2026-12-01T10:00:00Z")]),
		);
		expect(selectThread({ threads: state }, "msg_unknown")).toBeNull();

		state = threadsReducer(
			state,
			threadLoaded({ thread: summary("msg_a", 3, "2026-12-01T10:30:00Z"), messages: [] }),
		);
		state = threadsReducer(state, loaded(summary("msg_a", 2, "2026-12-01T10:20:00Z")));
		expect(selectThread({ threads: state }, "msg_a")?.replyCount).toBe(3);

		state = threadsReducer(state, loaded(summary("msg_a", 4, "2026-12-01T10:40:00Z")));
		expect(selectThread({ threads: state }, "msg_a")?.replyCount).toBe(4);
	});

	it("forgets everything on sign-out", () => {
		const state = threadsReducer(
			threadsReducer(undefined, loaded(summary("msg_a", 0, "2026-12-01T10:00:00Z"))),
			signedOut(),
		);

		expect(inDev(state)).toEqual([]);
	});
	it("keeps a deleted root's thread as a tombstone, also when an older snapshot lands", () => {
		let state = threadsReducer(undefined, loaded(summary("msg_1", 1, "2026-12-01T10:05:00Z")));
		state = threadsReducer(
			state,
			eventsReceived([
				{
					seq: ++seq,
					id: `evt_${seq}`,
					type: "message.deleted",
					occurred_at: "2026-12-01T10:07:00Z",
					actor: agent,
					subject: "thread:msg_1",
					payload: {
						message_id: "msg_1",
						thread_id: "msg_1",
						space_id: "spc_dev",
						author_id: agent.id,
					},
				},
			]),
		);
		state = threadsReducer(state, loaded(summary("msg_1", 1, "2026-12-01T10:05:00Z")));

		const thread = selectThread({ threads: state }, "msg_1");
		expect(thread?.root.body).toBe("");
		expect(thread?.root.deleted?.by).toEqual(agent);
		expect(thread?.replyCount).toBe(1);
	});

	it("edits a root in place: the thread keeps its place and activity, and an older snapshot doesn't undo it", () => {
		let state = threadsReducer(undefined, loaded(summary("msg_1", 1, "2026-12-01T10:05:00Z")));
		state = threadsReducer(
			state,
			eventsReceived([
				{
					seq: ++seq,
					id: `evt_${seq}`,
					type: "message.edited",
					occurred_at: "2026-12-01T10:40:00Z",
					actor: agent,
					subject: "thread:msg_1",
					payload: {
						message_id: "msg_1",
						thread_id: "msg_1",
						space_id: "spc_dev",
						author_id: agent.id,
						body: "Root, edited",
						version: 2,
					},
				},
			]),
		);
		state = threadsReducer(state, loaded(summary("msg_1", 1, "2026-12-01T10:05:00Z")));

		const thread = selectThread({ threads: state }, "msg_1");
		expect(thread?.root).toMatchObject({
			body: "Root, edited",
			version: 2,
			editedAt: "2026-12-01T10:40:00Z",
		});
		expect(thread?.lastActivityAt).toBe("2026-12-01T10:05:00Z");
	});

	describe("closing and archiving (#287)", () => {
		const lifecycle = (
			type: string,
			at: string,
			payload: Record<string, unknown> = {},
		): HubEvent => ({
			seq: ++seq,
			id: `evt_${seq}`,
			type,
			occurred_at: at,
			actor: agent,
			subject: "thread:msg_1",
			payload: { thread_id: "msg_1", space_id: "spc_dev", ...payload },
		});
		const start = () =>
			threadsReducer(
				undefined,
				loaded({ ...summary("msg_1", 0, "2026-12-01T10:00:00Z"), nothingOpen: true }),
			);
		const thread = (state: ReturnType<typeof threadsReducer>) =>
			selectThread({ threads: state }, "msg_1");

		it("thread.closed closes it with its reason and time", () => {
			const state = threadsReducer(
				start(),
				eventsReceived([lifecycle("thread.closed", "2026-12-02T10:00:00Z", { reason: "manual" })]),
			);

			expect(thread(state)).toMatchObject({
				state: "closed",
				closeReason: "manual",
				closedAt: "2026-12-02T10:00:00Z",
				nothingOpen: false,
			});
		});

		it("thread.archived archives it: it leaves the live threads and joins the archived ones", () => {
			let state = threadsReducer(
				start(),
				eventsReceived([
					lifecycle("thread.closed", "2026-12-02T10:00:00Z", { reason: "inactive" }),
				]),
			);
			state = threadsReducer(
				state,
				eventsReceived([lifecycle("thread.archived", "2026-12-04T10:00:00Z")]),
			);

			expect(thread(state)).toMatchObject({
				state: "archived",
				archivedAt: "2026-12-04T10:00:00Z",
			});
			expect(selectLiveThreadsInChannel({ threads: state }, "spc_dev")).toEqual([]);
			expect(
				selectArchivedThreadsInChannel({ threads: state }, "spc_dev").map((t) => t.id),
			).toEqual(["msg_1"]);
		});

		it("a reply to an archived thread brings it back: unarchived, then reopened, forgetting the close", () => {
			let state = threadsReducer(
				start(),
				eventsReceived([
					lifecycle("thread.closed", "2026-12-02T10:00:00Z", { reason: "manual" }),
					lifecycle("thread.archived", "2026-12-04T10:00:00Z"),
				]),
			);
			state = threadsReducer(
				state,
				eventsReceived([
					lifecycle("thread.unarchived", "2026-12-05T10:00:00Z"),
					lifecycle("thread.reopened", "2026-12-05T10:00:00Z"),
				]),
			);

			expect(thread(state)).toMatchObject({ state: "open" });
			expect(thread(state)).not.toHaveProperty("closeReason");
			expect(thread(state)).not.toHaveProperty("closedAt");
			expect(thread(state)).not.toHaveProperty("archivedAt");
			expect(selectLiveThreadsInChannel({ threads: state }, "spc_dev")).toHaveLength(1);
		});

		it("a reply withdraws the nothing-open suggestion", () => {
			const state = threadsReducer(
				start(),
				eventsReceived([posted("msg_2", "msg_1", "2026-12-01T10:30:00Z")]),
			);

			expect(thread(state)?.nothingOpen).toBe(false);
		});

		it("an archived snapshot (the Archived filter) is merged in", () => {
			const state = threadsReducer(
				undefined,
				archivedThreadsLoaded({
					threads: [{ ...summary("msg_1", 0, "2026-12-01T10:00:00Z"), state: "archived" }],
				}),
			);

			expect(selectArchivedThreadsInChannel({ threads: state }, "spc_dev")).toHaveLength(1);
		});
	});

	describe("mute and follow (#295)", () => {
		const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
		const asAnna = bootstrapReceived({
			me: { acting_as: anna },
			channels: [],
			seq: 1,
			inbox_pending: 0,
			connected_services: [],
		} as unknown as HubBootstrap);
		const notifySet = (actorId: string, threadId: string, mode: string): HubEvent => {
			seq++;
			return {
				seq,
				id: `evt_${seq}`,
				type: "thread.notify_set",
				occurred_at: "2026-12-01T11:00:00Z",
				actor: anna,
				subject: `thread:${threadId}`,
				payload: { actor_id: actorId, thread_id: threadId, mode },
			};
		};
		const start = () => {
			let state = threadsReducer(undefined, asAnna);
			state = threadsReducer(state, loaded(summary("msg_1", 0, "2026-12-01T10:00:00Z")));
			return state;
		};

		it("a thread follows what its own notify event says", () => {
			let state = threadsReducer(
				start(),
				eventsReceived([notifySet("usr_anna", "msg_1", "following")]),
			);
			expect(selectThread({ threads: state }, "msg_1")?.notify).toBe("following");

			state = threadsReducer(state, eventsReceived([notifySet("usr_anna", "msg_1", "muted")]));
			expect(selectThread({ threads: state }, "msg_1")?.notify).toBe("muted");

			state = threadsReducer(state, eventsReceived([notifySet("usr_anna", "msg_1", "normal")]));
			expect(selectThread({ threads: state }, "msg_1")?.notify).toBe("normal");
		});

		it("your agent's setting is its own and changes nothing here", () => {
			const state = threadsReducer(
				start(),
				eventsReceived([notifySet("agt_anna", "msg_1", "muted")]),
			);
			expect(selectThread({ threads: state }, "msg_1")?.notify).toBeUndefined();
		});

		it("a thread that is closed keeps its setting", () => {
			let state = threadsReducer(
				start(),
				eventsReceived([notifySet("usr_anna", "msg_1", "muted")]),
			);
			state = threadsReducer(
				state,
				eventsReceived([
					{
						seq: 900,
						id: "evt_900",
						type: "thread.closed",
						occurred_at: "2026-12-01T12:00:00Z",
						actor: anna,
						subject: "thread:msg_1",
						payload: { thread_id: "msg_1", space_id: "spc_dev", reason: "manual" },
					},
				]),
			);
			expect(selectThread({ threads: state }, "msg_1")).toMatchObject({
				state: "closed",
				notify: "muted",
			});
		});
	});

	it("reads a thread's repo as removed while an admin has taken it off the org's list (#617)", () => {
		const repoEvent = (type: "repo.added" | "repo.removed"): HubEvent => ({
			seq: ++seq,
			id: `evt_${seq}`,
			type,
			occurred_at: "2026-12-01T11:00:00Z",
			actor: { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" },
			subject: "repo:repo_1",
			payload:
				type === "repo.added"
					? {
							repo_id: "repo_1",
							remote: "github.com/acme/web-app",
							name: "Web app",
							default_branch: "main",
							added_by: "usr_anna",
						}
					: { repo_id: "repo_1", remote: "github.com/acme/web-app", removed_by: "usr_anna" },
		});
		let state = threadsReducer(
			undefined,
			loaded(
				{ ...summary("msg_a", 0, "2026-12-01T10:00:00Z"), repo: "github.com/acme/web-app" },
				{ ...summary("msg_b", 0, "2026-12-01T10:10:00Z"), repo: "github.com/acme/api" },
			),
		);
		state = threadsReducer(state, eventsReceived([repoEvent("repo.removed")]));
		expect(selectThread({ threads: state }, "msg_a")?.repoRemoved).toBe(true);
		expect(selectThread({ threads: state }, "msg_b")?.repoRemoved).toBeUndefined();
		state = threadsReducer(state, eventsReceived([repoEvent("repo.added")]));
		expect(selectThread({ threads: state }, "msg_a")?.repoRemoved).toBeUndefined();
	});
});
