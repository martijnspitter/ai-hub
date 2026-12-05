import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import type { Usage } from "../../types/usage.types";
import { selectUsage, selectUsageChanges, usageLoaded, usageReducer } from "../usage.slice";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const usage: Usage = {
	since: "2026-11-28T00:00:00Z",
	until: "2026-12-05T10:40:00Z",
	total: {
		turns: 1,
		inputTokens: 10,
		outputTokens: 2,
		cacheReadTokens: 0,
		cacheWriteTokens: 0,
		costUsd: 0.1,
		turnsWithoutCost: 0,
	},
	byDay: [],
	bySession: [],
	bySwarm: [],
};

function event(type: string): HubEvent {
	return {
		seq: 1,
		id: "evt_1",
		type,
		occurred_at: "2026-12-01T10:05:00Z",
		actor: anna,
		subject: "thread_session:ses_1",
		payload: {},
	};
}

const state = (s: ReturnType<typeof usageReducer>) => ({ usage: s });

describe("usage slice", () => {
	it("stores what was read", () => {
		const s = usageReducer(undefined, usageLoaded(usage));
		expect(selectUsage(state(s))).toEqual(usage);
	});

	it("counts a reported turn and a released session as a change, nothing else", () => {
		let s = usageReducer(undefined, eventsReceived([event("thread_session.usage_reported")]));
		s = usageReducer(s, eventsReceived([event("thread_session.released")]));
		s = usageReducer(s, eventsReceived([event("message.posted")]));
		expect(selectUsageChanges(state(s))).toBe(2);
	});

	it("forgets everything on sign out", () => {
		const s = usageReducer(usageReducer(undefined, usageLoaded(usage)), signedOut());
		expect(selectUsage(state(s))).toBeNull();
	});
});
