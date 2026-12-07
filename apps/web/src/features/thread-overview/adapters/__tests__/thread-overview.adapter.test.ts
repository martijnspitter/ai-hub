import { describe, expect, it } from "vitest";
import { toThreadOverview } from "../thread-overview.adapter";

const base = {
	thread_id: "msg_1",
	state: "open" as const,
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

describe("toThreadOverview status", () => {
	it("maps a whole status card", () => {
		const out = toThreadOverview({
			...base,
			status: {
				message_id: "msg_s",
				updated_at: "2026-12-01T10:00:00Z",
				card: {
					title: "Panel",
					state: "working",
					goal: "Ship it",
					decisions: [{ text: "A", message_id: "msg_a" }, { text: "B" }],
					open_points: [
						{
							text: "C",
							state: "open",
							owner: { id: "usr_anna", handle: "anna", display_name: "Anna" },
						},
					],
				},
			},
		});

		expect(out.status).toEqual({
			messageId: "msg_s",
			title: "Panel",
			state: "working",
			goal: "Ship it",
			decisions: [
				{ text: "A", messageId: "msg_a" },
				{ text: "B", messageId: null },
			],
			openPoints: [{ text: "C", state: "open", owner: "Anna" }],
			updatedAt: "2026-12-01T10:00:00Z",
		});
	});

	it("has no status without a card, and a bare card has empty lists", () => {
		expect(toThreadOverview(base).status).toBeNull();
		const bare = toThreadOverview({
			...base,
			status: {
				message_id: "msg_s",
				updated_at: "2026-12-01T10:00:00Z",
				card: { title: "T", state: "done" },
			},
		});
		expect(bare.status).toMatchObject({ goal: null, decisions: [], openPoints: [] });
	});
});
