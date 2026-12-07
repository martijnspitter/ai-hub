import { describe, expect, it } from "vitest";
import type { WorkItem, WorkStatus } from "../../types/work.types";
import {
	elapsedLabel,
	toWorkSelectables,
	workItemViewModel,
	workSectionsViewModel,
} from "../work.mapper";

const now = Date.parse("2026-12-01T12:00:00Z");

const session: WorkItem = {
	id: "ses_1",
	kind: "session",
	section: "agent",
	state: "idle",
	title: "Fix the flaky sync test",
	threadId: "msg_1",
	spaceId: "spc_1",
	channelName: "dev",
	repo: "github.com/acme/web-app",
	mode: "work",
	harness: "claude-code",
	since: "2026-12-01T11:55:00Z",
	who: [],
	askId: null,
	sessionId: "ses_1",
	stoppable: true,
	stopRequested: false,
	statusText: "Fix the flaky sync test: working",
	note: null,
	endReason: null,
};

describe("elapsedLabel", () => {
	it("says how long in minutes, hours or days", () => {
		expect(elapsedLabel("2026-12-01T11:59:50Z", now)).toBe("just now");
		expect(elapsedLabel("2026-12-01T11:55:00Z", now)).toBe("for 5 min");
		expect(elapsedLabel("2026-12-01T09:00:00Z", now)).toBe("for 3 h");
		expect(elapsedLabel("2026-11-27T12:00:00Z", now)).toBe("for 4 d");
	});
});

describe("workItemViewModel", () => {
	it("shows the state, where it runs, the status card and the actions", () => {
		const vm = workItemViewModel(session, now);
		expect(vm).toMatchObject({
			title: "Fix the flaky sync test",
			stateLabel: "idle",
			tone: "neutral",
			elapsed: "for 5 min",
			details: ["github.com/acme/web-app", "work mode", "claude-code"],
			statusText: "Fix the flaky sync test: working",
			link: { kind: "channel", channel: "dev", threadId: "msg_1" },
			openLabel: "Open thread",
			usageSessionId: "ses_1",
			stopSessionId: "ses_1",
		});
	});

	it("shows a session's note, why it waits", () => {
		const note = "Waiting: denied these commands:\n- Bash: make test";
		expect(workItemViewModel({ ...session, note }, now).note).toBe(note);
		expect(workItemViewModel(session, now).note).toBeNull();
	});

	it("opens a direct conversation's thread by its space, and calls answering what it is", () => {
		const vm = workItemViewModel(
			{
				...session,
				kind: "ask",
				section: "waiting_for_me",
				state: "waiting_on_person",
				channelName: "",
				stoppable: false,
				who: [{ id: "usr_bob", handle: "bob", displayName: "Bob" }],
			},
			now,
		);
		expect(vm).toMatchObject({
			link: { kind: "direct", conversationId: "spc_1", threadId: "msg_1" },
			openLabel: "Answer",
			who: "From Bob",
			stateLabel: "waiting on you",
			tone: "warning",
			stopSessionId: null,
		});
	});
});

describe("idle and ended sessions (#286)", () => {
	it("says an idle session resumes on the next message, and why one ended on its own", () => {
		expect(workItemViewModel(session, now)).toMatchObject({
			resumeNote: "Resumes on the next message.",
			endNote: null,
		});
		const ended = workItemViewModel(
			{ ...session, section: "done", state: "done", stoppable: false, endReason: "idle_timeout" },
			now,
		);
		expect(ended).toMatchObject({
			resumeNote: null,
			endNote: "Ended: it sat idle and nobody resumed it.",
		});
	});

	it("folds only idle sessions: working ones and other sections' items stay listed", () => {
		const status: WorkStatus = {
			agent: { id: "agt_anna", handle: "anna/agent", displayName: "Anna's agent" },
			items: [session, { ...session, id: "ses_2", state: "working" }],
			swarms: [],
			tasks: [],
		};
		const [agent] = workSectionsViewModel(status, now);
		expect(agent?.items.map((i) => i.id)).toEqual(["ses_2"]);
		expect(agent?.idleItems.map((i) => i.id)).toEqual(["ses_1"]);
	});
});

describe("workSectionsViewModel", () => {
	it("has every section, in order, empty ones saying so", () => {
		const status: WorkStatus = {
			agent: { id: "agt_anna", handle: "anna/agent", displayName: "Anna's agent" },
			items: [session],
			swarms: [],
			tasks: [],
		};
		const sections = workSectionsViewModel(status, now);
		expect(sections.map((s) => s.section)).toEqual([
			"agent",
			"waiting_on",
			"waiting_for_me",
			"done",
		]);
		expect(sections[0]?.title).toBe("Anna's agent's sessions");
		// An idle session is folded away, not listed with the sessions at work (#286).
		expect(sections[0]?.items).toHaveLength(0);
		expect(sections[0]?.idleItems.map((i) => i.id)).toEqual(["ses_1"]);
		expect(sections[0]?.idleTitle).toBe("Idle (1)");
		expect(sections[2]).toMatchObject({ items: [], empty: "Nobody waits on you." });
	});
});

describe("toWorkSelectables", () => {
	it("lists sub-agents, items and tasks in the order shown, each with where enter goes and its own actions", () => {
		const item = workItemViewModel(session, now);
		const selectables = toWorkSelectables(
			[
				{
					id: "swm_1",
					title: "Swarm",
					elapsed: "",
					summary: "",
					subAgents: [
						{
							key: "swm_1/1",
							label: "Sub-agent 1",
							brief: "",
							stateLabel: "Working",
							tone: "accent",
							stop: { swarmId: "swm_1", number: 1 },
						},
						{
							key: "swm_1/2",
							label: "Sub-agent 2",
							brief: "",
							stateLabel: "Ended",
							tone: "neutral",
							stop: null,
						},
					],
				},
			],
			[{ section: "agent", title: "", empty: "", items: [item], idleItems: [], idleTitle: "" }],
			[{ id: "tsk_1", title: "Task", elapsed: "", channel: "dev", threadId: "msg_9" }],
		);

		expect(selectables.map((s) => s.id)).toEqual(["swm_1/1", "swm_1/2", "ses_1", "tsk_1"]);
		expect(selectables[0]).toMatchObject({
			itemContexts: ["sub-agent"],
			itemData: { swarmId: "swm_1", number: "1" },
		});
		expect(selectables[1]?.itemContexts).toEqual([]);
		expect(selectables[2]).toMatchObject({
			openPath: "/channels/dev/threads/msg_1",
			itemContexts: ["work-session"],
			itemData: { sessionId: "ses_1" },
		});
		expect(selectables[3]?.openPath).toBe("/channels/dev/threads/msg_9");
	});

	it("adds the own-session context, with the runner's name, to a session of my own agent", () => {
		const item = workItemViewModel(session, now, { sessionId: "ses_1", runnerName: "anna-mbp" });
		const [selectable] = toWorkSelectables(
			[],
			[{ section: "agent", title: "", empty: "", items: [item], idleItems: [], idleTitle: "" }],
			[],
		);
		expect(selectable).toMatchObject({
			itemContexts: ["work-session", "own-session"],
			itemData: { sessionId: "ses_1", runnerName: "anna-mbp" },
		});
	});
});

describe("copy terminal command on session lines", () => {
	const status: WorkStatus = {
		agent: { id: "agt_anna", handle: "anna/agent", displayName: "Anna's agent" },
		items: [session],
		swarms: [],
		tasks: [],
	};
	const tails = (mine: string) => ({
		ofSession: (sessionId: string, agentId: string) =>
			agentId === mine ? { sessionId, runnerName: null } : null,
		ofThread: () => null,
	});

	it("is on a session of my own agent", () => {
		const [agent] = workSectionsViewModel(status, now, tails("agt_anna"));
		expect(agent?.idleItems[0]?.copyTail).toEqual({ sessionId: "ses_1", runnerName: "" });
	});

	it("is not on another agent's session", () => {
		const [agent] = workSectionsViewModel(status, now, tails("agt_bob"));
		expect(agent?.idleItems[0]?.copyTail).toBeNull();
	});
});
