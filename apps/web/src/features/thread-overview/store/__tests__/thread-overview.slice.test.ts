import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { ThreadOverview } from "../../types/overview.types";
import {
	selectOverviewRevision,
	selectThreadOverview,
	threadOverviewLoaded,
	threadOverviewReducer,
} from "../thread-overview.slice";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;

function event(seq: number, type: string, payload: HubEvent["payload"]): HubEvent {
	return {
		seq,
		id: `evt_${seq}`,
		type,
		occurred_at: "2026-12-01T10:00:00Z",
		actor: anna,
		subject: "thread:msg_1",
		payload,
	};
}

const overview: ThreadOverview = {
	threadId: "msg_1",
	state: "open",
	agents: [],
	waitingOn: [],
	references: [],
	liveEvents: null,
	participants: [],
	subAgents: [],
	overview: {
		status: "idle",
		goal: "",
	},
	topics: {
		counts: { total: 0, done: 0, inProgress: 0, notStarted: 0, stuck: 0, waiting: 0 },
		items: [],
	},
};

const init = threadOverviewReducer(undefined, { type: "@@init" });
const root = (threadOverview: typeof init) => ({ threadOverview });

describe("thread overview slice", () => {
	it("keeps the newest read of a thread", () => {
		let s = threadOverviewReducer(init, threadOverviewLoaded(overview));
		s = threadOverviewReducer(s, threadOverviewLoaded({ ...overview, state: "closed" }));

		expect(selectThreadOverview(root(s), "msg_1")?.state).toBe("closed");
		expect(selectThreadOverview(root(s), "msg_2")).toBeUndefined();
	});

	it("counts the events of a thread that may change its overview, and no others", () => {
		const s = threadOverviewReducer(
			init,
			eventsReceived([
				event(1, "message.posted", { thread_id: "msg_1" }),
				event(2, "ask.created", { thread_id: "msg_1" }),
				event(3, "ask.created", { thread_id: "msg_2" }),
				event(4, "channel.created", { thread_id: "msg_1" }),
			]),
		);

		expect(selectOverviewRevision(root(s), "msg_1")).toBe(2);
		expect(selectOverviewRevision(root(s), "msg_2")).toBe(1);
		expect(selectOverviewRevision(root(s), "msg_3")).toBe(0);
	});

	it("counts an agent's update of the Overview for its thread (#548)", () => {
		const s = threadOverviewReducer(
			init,
			eventsReceived([
				event(1, "thread.overview_updated", {
					thread_id: "msg_1",
					version: 2,
					updated_by: "agt_a",
				}),
				event(2, "thread.overview_updated", {
					thread_id: "msg_2",
					version: 1,
					updated_by: "agt_a",
				}),
			]),
		);

		expect(selectOverviewRevision(root(s), "msg_1")).toBe(1);
		expect(selectOverviewRevision(root(s), "msg_2")).toBe(1);
		expect(selectOverviewRevision(root(s), "msg_3")).toBe(0);
	});

	it("counts a stored artifact for its thread: the diff of a commit the hub opened brings the commit's title (#850)", () => {
		const s = threadOverviewReducer(
			init,
			eventsReceived([
				event(1, "artifact.posted", {
					artifact_id: "art_1",
					kind: "diff",
					thread_id: "msg_1",
					name: "Retry with capped backoff",
					media_type: "application/vnd.ai-hub.diff+json",
					size: 10,
					sha256: "sha-art_1",
					source: "commit:acme/web-app@4e1c9d2a7b8f0123456789abcdef0123456789ab",
				}),
			]),
		);

		expect(selectOverviewRevision(root(s), "msg_1")).toBe(1);
		expect(selectOverviewRevision(root(s), "msg_2")).toBe(0);
	});

	it("counts an event that names no thread (an ask answered) for every thread", () => {
		const s = threadOverviewReducer(
			init,
			eventsReceived([
				event(1, "ask.answered", { ask_id: "ask_1" }),
				event(2, "thread.agent_activity_changed", { thread_id: "msg_1" }),
			]),
		);

		expect(selectOverviewRevision(root(s), "msg_1")).toBe(2);
		expect(selectOverviewRevision(root(s), "msg_9")).toBe(1);
	});

	it("forgets everything when signing out", () => {
		let s = threadOverviewReducer(init, threadOverviewLoaded(overview));
		s = threadOverviewReducer(
			s,
			eventsReceived([event(1, "message.posted", { thread_id: "msg_1" })]),
		);
		expect(threadOverviewReducer(s, signedOut())).toEqual(init);
	});

	describe("thread.linked_item_changed (#636)", () => {
		const reference = {
			kind: "pull_request",
			repo: "acme/web-app",
			number: 12,
			url: "https://github.com/acme/web-app/pull/12",
			label: "acme/web-app#12",
			title: "Retry migration",
			state: "open",
			source: "card",
			author: null,
			reviewers: [],
			withheld: [],
			linkedBy: "message",
			provider: null,
			status: null,
			stateType: null,
			assignee: null,
			priority: null,
			ci: null,
		};
		const changed = (over: Record<string, unknown> = {}) =>
			event(1, "thread.linked_item_changed", {
				thread_id: "msg_1",
				source: "github",
				repository: "acme/web-app",
				number: 12,
				kind: "pull_request",
				title: "Retry migration",
				state: "merged",
				previous_state: "open",
				change: "merged",
				url: "https://github.com/acme/web-app/pull/12",
				author: "anna",
				reviewers: ["bob"],
				withheld: [],
				...over,
			});
		const loaded = threadOverviewReducer(
			init,
			threadOverviewLoaded({ ...overview, references: [reference] }),
		);

		it("moves the reference to its new state in place, and makes no read follow", () => {
			const s = threadOverviewReducer(loaded, eventsReceived([changed()]));

			expect(selectThreadOverview(root(s), "msg_1")?.references).toEqual([
				{
					...reference,
					state: "merged",
					source: "webhook",
					author: "anna",
					reviewers: ["bob"],
					provider: "github",
				},
			]);
			expect(selectOverviewRevision(root(s), "msg_1")).toBe(0);
		});

		it("shows a title withheld as none, and keeps what it says withheld", () => {
			const s = threadOverviewReducer(
				loaded,
				eventsReceived([changed({ title: "", withheld: ["title"] })]),
			);
			expect(selectThreadOverview(root(s), "msg_1")?.references[0]).toMatchObject({
				title: null,
				withheld: ["title"],
			});
		});

		it("adds an item the Overview doesn't know yet, and ignores a thread nobody read", () => {
			const s = threadOverviewReducer(
				loaded,
				eventsReceived([changed({ number: 13, kind: "issue", state: "open", reviewers: null })]),
			);
			expect(selectThreadOverview(root(s), "msg_1")?.references.at(1)).toMatchObject({
				kind: "issue",
				number: 13,
				label: "acme/web-app#13",
				state: "open",
				reviewers: [],
			});
			const other = threadOverviewReducer(init, eventsReceived([changed()]));
			expect(selectThreadOverview(root(other), "msg_1")).toBeUndefined();
		});

		it("drops a Linear issue that was unlinked (thread.issue_unlinked, #643), with no read", () => {
			const issue = { ...reference, label: "ENG-1234", provider: "linear" };
			const withIssue = threadOverviewReducer(
				init,
				threadOverviewLoaded({ ...overview, references: [reference, issue] }),
			);
			const s = threadOverviewReducer(
				withIssue,
				eventsReceived([
					event(2, "thread.issue_unlinked", { thread_id: "msg_1", issue: "ENG-1234" }),
				]),
			);
			expect(selectThreadOverview(root(s), "msg_1")?.references).toEqual([reference]);
			expect(selectOverviewRevision(root(s), "msg_1")).toBe(0);
		});
	});
});
