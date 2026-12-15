import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import { emptyScheduleDraft } from "../../types/scheduled-message.types";
import {
	scheduleDraftChanged,
	scheduleDraftsReducer,
	selectScheduleDraft,
} from "../schedule-drafts.slice";

const draftOf = (state: ReturnType<typeof scheduleDraftsReducer>, scope: string) =>
	selectScheduleDraft({ scheduleDrafts: state }, scope);

describe("schedule drafts slice", () => {
	it("starts closed and empty", () => {
		expect(draftOf(scheduleDraftsReducer(undefined, { type: "init" }), "s1")).toEqual(
			emptyScheduleDraft,
		);
	});

	it("keeps what is chosen, per view scope", () => {
		const state = scheduleDraftsReducer(
			undefined,
			scheduleDraftChanged({ scope: "s1", change: { open: true, choice: "tomorrow" } }),
		);
		expect(draftOf(state, "s1")).toEqual({ ...emptyScheduleDraft, open: true, choice: "tomorrow" });
		expect(draftOf(state, "s2")).toEqual(emptyScheduleDraft);
	});

	it("merges a change into what is there", () => {
		let state = scheduleDraftsReducer(
			undefined,
			scheduleDraftChanged({
				scope: "s1",
				change: { open: true, choice: "custom", date: "2026-12-18" },
			}),
		);
		state = scheduleDraftsReducer(
			state,
			scheduleDraftChanged({ scope: "s1", change: { time: "09:00" } }),
		);
		expect(draftOf(state, "s1")).toMatchObject({ open: true, date: "2026-12-18", time: "09:00" });
	});

	it("forgets a picker when its view scope ends, and all of them on sign-out", () => {
		let state = scheduleDraftsReducer(
			undefined,
			scheduleDraftChanged({ scope: "s1", change: { open: true } }),
		);
		state = scheduleDraftsReducer(
			state,
			scheduleDraftChanged({ scope: "s2", change: { open: true } }),
		);
		state = scheduleDraftsReducer(state, viewScopeEnded("s1"));
		expect(draftOf(state, "s1")).toEqual(emptyScheduleDraft);
		expect(draftOf(state, "s2").open).toBe(true);
		expect(draftOf(scheduleDraftsReducer(state, signedOut()), "s2")).toEqual(emptyScheduleDraft);
	});
});
