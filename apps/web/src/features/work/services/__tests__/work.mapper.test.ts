import { describe, expect, it } from "vitest";
import type { WorkItem, WorkStatus } from "../../types/work.types";
import { elapsedLabel, workItemViewModel, workSectionsViewModel } from "../work.mapper";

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
			stopSessionId: "ses_1",
		});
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
		expect(sections[0]?.items).toHaveLength(1);
		expect(sections[2]).toMatchObject({ items: [], empty: "Nobody waits on you." });
	});
});
