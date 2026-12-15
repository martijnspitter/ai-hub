import { describe, expect, it } from "vitest";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import { emptyDraft } from "../../types/new-thread.types";
import {
	newThreadChanged,
	newThreadReducer,
	selectNewThreadDraft,
	selectNewThreadMe,
} from "../new-thread.slice";

const state = (...actions: Parameters<typeof newThreadReducer>[1][]) =>
	actions.reduce(newThreadReducer, newThreadReducer(undefined, { type: "@@init" }));
const root = (newThread: ReturnType<typeof state>) => ({ newThread });

describe("new thread slice", () => {
	it("has an empty, closed form for a channel nobody typed into", () => {
		expect(selectNewThreadDraft(root(state()), "dev")).toEqual(emptyDraft);
		expect(emptyDraft.open).toBe(false);
	});

	it("merges what is typed into the form of one channel and leaves the others", () => {
		const typed = state(
			newThreadChanged({ channel: "dev", change: { open: true } }),
			newThreadChanged({ channel: "dev", change: { title: "Retry queue" } }),
		);
		expect(selectNewThreadDraft(root(typed), "dev")).toEqual({
			...emptyDraft,
			open: true,
			title: "Retry queue",
		});
		expect(selectNewThreadDraft(root(typed), "ops")).toEqual(emptyDraft);
	});

	it("puts a channel's form back to empty when a thread started", () => {
		const started = state(
			newThreadChanged({ channel: "dev", change: { open: true, title: "Retry queue" } }),
			newThreadChanged({ channel: "dev", change: emptyDraft }),
		);
		expect(selectNewThreadDraft(root(started), "dev")).toEqual(emptyDraft);
	});

	it("knows you and your agent from the bootstrap, and forgets both and every draft on sign-out", () => {
		const me = {
			user: { id: "usr_1", handle: "anna", display_name: "Anna" },
			agent: { id: "agt_1", handle: "anna-agent", display_name: "Anna's agent" },
			acting_as: { type: "user", id: "usr_1", handle: "anna", display_name: "Anna" },
		};
		const signedIn = state(
			bootstrapReceived({ me } as unknown as Parameters<typeof bootstrapReceived>[0]),
			newThreadChanged({ channel: "dev", change: { title: "x" } }),
		);
		expect(selectNewThreadMe(root(signedIn))).toEqual({
			actor: me.acting_as,
			agentHandle: "anna-agent",
			agentName: "Anna's agent",
		});
		const out = newThreadReducer(signedIn, signedOut());
		expect(selectNewThreadMe(root(out))).toBeNull();
		expect(selectNewThreadDraft(root(out), "dev")).toEqual(emptyDraft);
	});
});
