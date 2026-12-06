import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { AgentActivity } from "../../types/activity.types";
import { activityReducer, selectThreadActivity, threadActivityLoaded } from "../activity.slice";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;

function changed(seq: number, agent: string, state: string, since: string, extra = {}): HubEvent {
	return {
		seq,
		id: `evt_${seq}`,
		type: "thread.agent_activity_changed",
		occurred_at: since,
		actor: anna,
		subject: "thread:msg_1",
		payload: {
			thread_id: "msg_1",
			agent_id: `agt_${agent}`,
			agent_handle: `${agent}/agent`,
			agent_name: `${agent}'s agent`,
			owner_name: agent,
			state,
			since,
			...extra,
		},
	};
}

const init = activityReducer(undefined, { type: "@@init" });
const root = (activity: typeof init) => ({ activity });
const states = (s: typeof init) =>
	(selectThreadActivity(root(s), "msg_1") ?? []).map((a) => `${a.agentId}:${a.state}`);

describe("activity slice", () => {
	it("follows an agent through its states, and drops it when it is idle", () => {
		let s = activityReducer(
			init,
			eventsReceived([
				changed(1, "anna", "queued", "2026-12-01T10:00:00Z", { runner_offline: true }),
			]),
		);
		expect(selectThreadActivity(root(s), "msg_1")).toEqual<AgentActivity[]>([
			{
				agentId: "agt_anna",
				handle: "anna/agent",
				name: "anna's agent",
				ownerName: "anna",
				state: "queued",
				runnerOffline: true,
				askId: null,
				since: "2026-12-01T10:00:00Z",
				queuedCount: 0,
				queuedMessageIds: [],
			},
		]);
		s = activityReducer(s, eventsReceived([changed(2, "anna", "working", "2026-12-01T10:00:05Z")]));
		expect(states(s)).toEqual(["agt_anna:working"]);
		s = activityReducer(s, eventsReceived([changed(3, "anna", "idle", "2026-12-01T10:00:30Z")]));
		expect(selectThreadActivity(root(s), "msg_1")).toBeUndefined();
	});

	it("keeps what is queued, and an event without it clears it", () => {
		let s = activityReducer(
			init,
			eventsReceived([
				changed(1, "anna", "working", "2026-12-01T10:00:00Z", {
					queued_count: 2,
					queued_message_ids: ["msg_a", "msg_b"],
				}),
			]),
		);
		expect(selectThreadActivity(root(s), "msg_1")?.[0]).toMatchObject({
			queuedCount: 2,
			queuedMessageIds: ["msg_a", "msg_b"],
		});
		s = activityReducer(s, eventsReceived([changed(2, "anna", "working", "2026-12-01T10:00:00Z")]));
		expect(selectThreadActivity(root(s), "msg_1")?.[0]).toMatchObject({
			queuedCount: 0,
			queuedMessageIds: [],
		});
	});

	it("keeps agents apart, the longest at it first", () => {
		const s = activityReducer(
			init,
			eventsReceived([
				changed(1, "bob", "working", "2026-12-01T10:00:09Z"),
				changed(2, "anna", "needs_approval", "2026-12-01T10:00:00Z", { ask_id: "ask_1" }),
			]),
		);
		expect(states(s)).toEqual(["agt_anna:needs_approval", "agt_bob:working"]);
		expect(selectThreadActivity(root(s), "msg_1")?.[0]?.askId).toBe("ask_1");
	});

	it("ignores a state it doesn't know, and other events", () => {
		const s = activityReducer(
			init,
			eventsReceived([
				changed(1, "anna", "dreaming", "2026-12-01T10:00:00Z"),
				{ ...changed(2, "bob", "working", "2026-12-01T10:00:00Z"), type: "message.posted" },
			]),
		);
		expect(s.byThread).toEqual({});
	});

	it("is seeded by a read and replaced by the next one", () => {
		const a: AgentActivity = {
			agentId: "agt_anna",
			handle: "anna/agent",
			name: "Anna's agent",
			ownerName: "Anna",
			state: "working",
			runnerOffline: false,
			askId: null,
			since: "2026-12-01T10:00:00Z",
			queuedCount: 0,
			queuedMessageIds: [],
		};
		let s = activityReducer(init, threadActivityLoaded({ threadId: "msg_1", agents: [a] }));
		expect(states(s)).toEqual(["agt_anna:working"]);
		s = activityReducer(s, threadActivityLoaded({ threadId: "msg_1", agents: [] }));
		expect(selectThreadActivity(root(s), "msg_1")).toBeUndefined();
	});

	it("resets when signed out", () => {
		const s = activityReducer(
			activityReducer(
				init,
				eventsReceived([changed(1, "anna", "working", "2026-12-01T10:00:00Z")]),
			),
			signedOut(),
		);
		expect(s).toEqual(init);
	});
});
