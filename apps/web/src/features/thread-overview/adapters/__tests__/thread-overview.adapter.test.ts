import { describe, expect, it } from "vitest";
import { toThreadOverview } from "../thread-overview.adapter";

const base = {
	thread_id: "msg_1",
	state: "open" as const,
	overview: {
		version: 0,
		status: "idle" as const,
		agent_status: "idle" as const,
		goal: "",
		decisions: [],
		open_points: [],
		steps: [],
	},
	agents: [],
	waiting_on: [],
	references: [],
	participants: [],
	topics: {
		items: [],
		counts: { total: 0, done: 0, in_progress: 0, not_started: 0, stuck: 0, waiting: 0 },
	},
	activity: { items: [], more: false },
};

describe("toThreadOverview overview", () => {
	it("maps the Overview's fields and the status shown", () => {
		const out = toThreadOverview({
			...base,
			overview: {
				version: 3,
				status: "blocked",
				agent_status: "blocked",
				goal: "Ship it",
				decisions: [{ text: "A", message_id: "msg_a" }, { text: "B" }],
				open_points: [
					{
						text: "C",
						state: "open",
						owner: { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" },
					},
				],
				steps: [{ title: "Schema", state: "done" }],
				updated_at: "2026-12-01T10:00:00Z",
				updated_by: {
					type: "agent",
					id: "agt_a",
					handle: "anna/agent",
					display_name: "Anna's agent",
				},
			},
		});

		expect(out.overview).toEqual({
			version: 3,
			status: "blocked",
			goal: "Ship it",
			decisions: [
				{ text: "A", messageId: "msg_a" },
				{ text: "B", messageId: null },
			],
			openPoints: [{ text: "C", state: "open", owner: "Anna" }],
			steps: [{ title: "Schema", state: "done" }],
			updatedAt: "2026-12-01T10:00:00Z",
			updatedBy: "Anna's agent",
		});
	});

	it("maps an Overview nothing was set on, and ignores the deprecated status", () => {
		const out = toThreadOverview({
			...base,
			status: {
				message_id: "msg_1",
				updated_at: "2026-12-01T10:00:00Z",
				card: { title: "T", state: "done" },
			},
		});
		expect(out.overview).toMatchObject({
			version: 0,
			status: "idle",
			goal: "",
			updatedAt: null,
			updatedBy: null,
		});
		expect(out).not.toHaveProperty("status");
	});
});

describe("toThreadOverview topics", () => {
	it("maps the counts and the items", () => {
		const out = toThreadOverview({
			...base,
			topics: {
				counts: { total: 1, done: 0, in_progress: 1, not_started: 0, stuck: 0, waiting: 0 },
				items: [
					{
						kind: "handoff",
						title: "Run it",
						bucket: "in_progress",
						state: "working",
						who: [{ type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" }],
						id: "hnd_1",
					},
				],
			},
		});

		expect(out.topics.counts).toEqual({
			total: 1,
			done: 0,
			inProgress: 1,
			notStarted: 0,
			stuck: 0,
			waiting: 0,
		});
		expect(out.topics.items[0]).toMatchObject({
			kind: "handoff",
			bucket: "in_progress",
			messageId: null,
			who: [{ name: "Anna" }],
		});
	});
});
