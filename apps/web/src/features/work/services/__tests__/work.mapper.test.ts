import { describe, expect, it } from "vitest";
import type { WorkItem, WorkStatus } from "../../types/work.types";
import {
	elapsedLabel,
	toSessionsToStopViewData,
	toSubAgentsToStopViewData,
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
		};
		const [, agent] = workSectionsViewModel(status, now);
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
		};
		const sections = workSectionsViewModel(status, now);
		// "Waiting on you" first (#730): what you answer stays put while sessions come and go.
		expect(sections.map((s) => s.section)).toEqual([
			"waiting_for_me",
			"agent",
			"waiting_on",
			"done",
		]);
		expect(sections[1]?.title).toBe("Anna's agent's sessions");
		// An idle session is folded away, not listed with the sessions at work (#286).
		expect(sections[1]?.items).toHaveLength(0);
		expect(sections[1]?.idleItems.map((i) => i.id)).toEqual(["ses_1"]);
		expect(sections[1]?.idleTitle).toBe("Idle (1)");
		expect(sections[0]).toMatchObject({ items: [], empty: "Nobody waits on you." });
	});
});

describe("toWorkSelectables", () => {
	it("lists sub-agents, and items in the order shown, each with where enter goes and its own actions", () => {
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
		);

		expect(selectables.map((s) => s.id)).toEqual(["swm_1/1", "swm_1/2", "ses_1"]);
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
	});

	it("puts what waits on you before the swarms, as the page shows it (#730)", () => {
		const forMe = workItemViewModel(
			{ ...session, id: "ask_1", kind: "ask", section: "waiting_for_me", sessionId: null },
			now,
		);
		const agent = workItemViewModel(session, now);
		const swarm = {
			id: "swm_1",
			title: "Swarm",
			elapsed: "",
			summary: "",
			subAgents: [
				{
					key: "swm_1/1",
					label: "",
					brief: "",
					stateLabel: "",
					tone: "accent" as const,
					stop: null,
				},
			],
		};
		const selectables = toWorkSelectables(
			[swarm],
			[
				{
					section: "waiting_for_me",
					title: "",
					empty: "",
					items: [forMe],
					idleItems: [],
					idleTitle: "",
				},
				{ section: "agent", title: "", empty: "", items: [agent], idleItems: [], idleTitle: "" },
			],
		);
		expect(selectables.map((s) => s.id)).toEqual(["ask_1", "swm_1/1", "ses_1"]);
	});

	it("adds the own-session context, with the runner's name, to a session of my own agent", () => {
		const item = workItemViewModel(session, now, {
			sessionId: "ses_1",
			runnerName: "anna-mbp",
			viewers: [],
			label: "Copy terminal command",
			actedNote: null,
		});
		const [selectable] = toWorkSelectables(
			[],
			[{ section: "agent", title: "", empty: "", items: [item], idleItems: [], idleTitle: "" }],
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
	};
	const tails = (mine: string) => ({
		ofSession: (sessionId: string, agentId: string) =>
			agentId === mine
				? {
						sessionId,
						runnerName: null,
						viewers: [],
						label: "Copy terminal command",
						actedNote: null,
					}
				: null,
		ofThread: () => null,
	});

	it("is on a session of my own agent", () => {
		const [, agent] = workSectionsViewModel(status, now, tails("agt_anna"));
		expect(agent?.idleItems[0]?.copyTail).toEqual({
			sessionId: "ses_1",
			runnerName: "",
			viewers: [],
			label: "Copy terminal command",
			actedNote: null,
		});
	});

	it("is not on another agent's session", () => {
		const [, agent] = workSectionsViewModel(status, now, tails("agt_bob"));
		expect(agent?.idleItems[0]?.copyTail).toBeNull();
	});
});

describe("toSessionsToStopViewData", () => {
	const status = (items: WorkItem[]): WorkStatus => ({
		agent: { id: "agt_1", handle: "anna/agent", displayName: "Anna's agent" },
		items,
		swarms: [],
	});

	it("lists the open sessions that may be stopped: harness, state and age as the hint", () => {
		const stopping = { ...session, id: "ses_9", sessionId: "ses_9", stopRequested: true };
		const ask: WorkItem = { ...session, id: "ask_1", kind: "ask", sessionId: null };
		const ended: WorkItem = { ...session, id: "ses_8", sessionId: "ses_8", stoppable: false };
		const data = toSessionsToStopViewData(status([session, stopping, ask, ended]), "ready", now);
		expect(data.state).toBe("ready");
		expect(data.items).toHaveLength(1);
		expect(data.items[0]).toMatchObject({
			id: "ses_1",
			label: "Fix the flaky sync test",
			hint: "claude-code · idle · for 5 min",
		});
	});

	it("↵ asks to confirm, ⌘K opens the thread, and the detail pane says where it works", () => {
		const [item] = toSessionsToStopViewData(status([session]), "ready", now).items;
		expect(item?.actions.primary).toEqual({
			actionId: "session.confirmStop",
			data: { sessionId: "ses_1", label: "Fix the flaky sync test" },
			label: "actions.session.confirmStop",
		});
		expect(item?.actions.more).toEqual([
			{
				actionId: "nav.open",
				data: { path: "/channels/dev/threads/msg_1" },
				label: "actions.stop.openThread",
			},
		]);
		expect(item?.detail).toMatchObject({
			thread: "Fix the flaky sync test",
			channel: "#dev",
			status: "Fix the flaky sync test: working",
		});
	});

	it("waits for the work, says when it could not be read, and is empty when nothing runs", () => {
		expect(toSessionsToStopViewData(null, "loading", now)).toEqual({ state: "loading", items: [] });
		expect(toSessionsToStopViewData(null, "failed", now).state).toBe("failed");
		expect(toSessionsToStopViewData(status([]), "ready", now)).toEqual({
			state: "ready",
			items: [],
		});
	});
});

describe("toSubAgentsToStopViewData", () => {
	const sub = (number: number, state: "running" | "done" | "stopping" | "requested") => ({
		number,
		label: `Anna's agent › sub-agent ${number}`,
		brief: `Brief ${number}`,
		state,
	});
	const status: WorkStatus = {
		agent: { id: "agt_1", handle: "anna/agent", displayName: "Anna's agent" },
		items: [],
		swarms: [
			{
				id: "swm_1",
				title: "Migrate the billing tests",
				createdAt: "2026-12-01T11:50:00Z",
				subAgents: [sub(1, "running"), sub(2, "done"), sub(3, "stopping"), sub(4, "requested")],
			},
		],
	};

	it("lists the sub-agents at work or waiting for a runner, with swarm, state and age", () => {
		const data = toSubAgentsToStopViewData(status, "ready", now);
		expect(data.items.map((item) => [item.id, item.hint])).toEqual([
			["swm_1/1", "Migrate the billing tests · running · for 10 min"],
			["swm_1/4", "Migrate the billing tests · waiting for a runner · for 10 min"],
		]);
	});

	it("↵ asks to confirm, ⌘K opens the swarm, the detail pane has the brief", () => {
		const [item] = toSubAgentsToStopViewData(status, "ready", now).items;
		expect(item?.actions.primary).toEqual({
			actionId: "subAgent.confirmStop",
			data: { swarmId: "swm_1", number: "1", label: "Anna's agent › sub-agent 1" },
			label: "actions.subAgent.confirmStop",
		});
		expect(item?.actions.more?.[0]).toMatchObject({
			actionId: "nav.open",
			data: { path: "/swarms/swm_1" },
		});
		expect(item?.detail).toMatchObject({ swarm: "Migrate the billing tests", brief: "Brief 1" });
	});

	it("waits for the work and says when it could not be read", () => {
		expect(toSubAgentsToStopViewData(null, "loading", now)).toEqual({
			state: "loading",
			items: [],
		});
		expect(toSubAgentsToStopViewData(null, "failed", now).state).toBe("failed");
	});
});
