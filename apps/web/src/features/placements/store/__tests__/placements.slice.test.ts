import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import { placementKey, type RunnerPlacement } from "../../types/placements.types";
import {
	placementDraftChanged,
	placementsReducer,
	runnerPlacementsLoaded,
} from "../placements.slice";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
let seq = 0;
const event = (type: string, payload: HubEvent["payload"], occurredAt = "2026-12-09T10:00:00Z") =>
	({
		seq: ++seq,
		id: `evt_${seq}`,
		type,
		occurred_at: occurredAt,
		actor: anna,
		subject: "runner:run_a",
		payload,
	}) satisfies HubEvent;
const set = (repoId: string, mode: "automatic" | "folder", folder = "") =>
	event("runner.repo_placement_set", {
		runner_id: "run_a",
		agent_id: "agt_anna",
		repo_id: repoId,
		mode,
		folder,
	});
const checked = (repoId: string, check: string, at?: string) =>
	event(
		"runner.repo_placement_checked",
		{ runner_id: "run_a", agent_id: "agt_anna", repo_id: repoId, check },
		at,
	);

const automaticWeb: RunnerPlacement = {
	repoId: "repo_web",
	mode: "automatic",
	folder: null,
	check: null,
	checkedAt: null,
};
const loaded = () =>
	placementsReducer(
		undefined,
		runnerPlacementsLoaded({ runnerId: "run_a", placements: [automaticWeb] }),
	);

describe("placements slice", () => {
	it("keeps what was read per runner and forgets it on sign out", () => {
		expect(placementsReducer(undefined, { type: "init" }).byRunner).toEqual({});
		expect(loaded().byRunner.run_a?.repo_web).toEqual(automaticWeb);
		expect(placementsReducer(loaded(), signedOut()).byRunner).toEqual({});
	});

	it("runner.repo_placement_set switches a repo to a folder and resets its check", () => {
		let state = placementsReducer(loaded(), eventsReceived([checked("repo_web", "ok")]));
		state = placementsReducer(
			state,
			eventsReceived([set("repo_web", "folder", "/Users/anna/src/web")]),
		);
		expect(state.byRunner.run_a?.repo_web).toEqual({
			repoId: "repo_web",
			mode: "folder",
			folder: "/Users/anna/src/web",
			check: null,
			checkedAt: null,
		});
	});

	it("runner.repo_placement_set back to automatic drops the folder", () => {
		let state = placementsReducer(loaded(), eventsReceived([set("repo_web", "folder", "/x")]));
		state = placementsReducer(state, eventsReceived([set("repo_web", "automatic")]));
		expect(state.byRunner.run_a?.repo_web).toMatchObject({ mode: "automatic", folder: null });
	});

	it("runner.repo_placement_checked records what the daemon found and when", () => {
		let state = placementsReducer(loaded(), eventsReceived([set("repo_web", "folder", "/x")]));
		state = placementsReducer(
			state,
			eventsReceived([checked("repo_web", "not_a_repo", "2026-12-09T10:05:00Z")]),
		);
		expect(state.byRunner.run_a?.repo_web).toMatchObject({
			mode: "folder",
			folder: "/x",
			check: "not_a_repo",
			checkedAt: "2026-12-09T10:05:00Z",
		});
	});

	it("a check for a repo it had no row for starts from automatic", () => {
		const state = placementsReducer(loaded(), eventsReceived([checked("repo_api", "environment")]));
		expect(state.byRunner.run_a?.repo_api).toMatchObject({
			mode: "automatic",
			check: "environment",
		});
	});

	it("ignores events of a runner it has not read yet", () => {
		const state = placementsReducer(undefined, eventsReceived([set("repo_web", "folder", "/x")]));
		expect(state.byRunner).toEqual({});
	});

	it("keeps a draft per view scope and row, and drops it with the scope", () => {
		const key = placementKey("run_a", "repo_web");
		let state = placementsReducer(
			undefined,
			placementDraftChanged({ scope: "s1", key, change: { mode: "folder", folder: "/Us" } }),
		);
		expect(state.drafts.s1?.[key]).toEqual({ mode: "folder", folder: "/Us" });
		state = placementsReducer(state, placementDraftChanged({ scope: "s1", key, change: null }));
		expect(state.drafts.s1?.[key]).toBeUndefined();
		state = placementsReducer(
			state,
			placementDraftChanged({ scope: "s1", key, change: { mode: "folder", folder: "" } }),
		);
		expect(placementsReducer(state, viewScopeEnded("s1")).drafts).toEqual({});
	});

	it("drops a row's draft once its saved choice arrives", () => {
		const key = placementKey("run_a", "repo_web");
		let state = placementsReducer(
			loaded(),
			placementDraftChanged({ scope: "s1", key, change: { mode: "folder", folder: "/x" } }),
		);
		state = placementsReducer(state, eventsReceived([set("repo_web", "folder", "/x")]));
		expect(state.drafts.s1?.[key]).toBeUndefined();
	});
});
