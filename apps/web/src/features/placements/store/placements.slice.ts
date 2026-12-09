import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import { type PlacementDraft, placementKey, type RunnerPlacement } from "../types/placements.types";
import { RUNNER_REPO_PLACEMENT_CHECKED, RUNNER_REPO_PLACEMENT_SET } from "./placements-events";

/** A row's controls were changed: `change` is merged into its draft, `null` drops it. */
export interface PlacementDraftChange {
	readonly scope: string;
	readonly key: string;
	readonly change: PlacementDraft | null;
}

interface PlacementsState {
	/** By runner id, then repo id; a runner is absent until its placements were read. Folders are yours alone: reset on sign out. */
	readonly byRunner: Record<string, Record<string, RunnerPlacement>>;
	/** Unsaved changes by view scope, then row key. */
	readonly drafts: Record<string, Record<string, PlacementDraft>>;
}

const initialState: PlacementsState = { byRunner: {}, drafts: {} };

const automatic = (repoId: string): RunnerPlacement => ({
	repoId,
	mode: "automatic",
	folder: null,
	check: null,
	checkedAt: null,
});

// Seeded by `list_runner_repo_placements`, kept live by the owner's `runner.repo_placement_set` (a new folder resets its
// check) and `runner.repo_placement_checked` (what the daemon found). An event for a runner not read yet is ignored: the
// read that follows has it. A saved row's draft is dropped when its `_set` arrives.
const placementsSlice = createSlice({
	name: "placements",
	initialState,
	reducers: {
		runnerPlacementsLoaded(
			state,
			action: PayloadAction<{ runnerId: string; placements: readonly RunnerPlacement[] }>,
		) {
			state.byRunner[action.payload.runnerId] = Object.fromEntries(
				action.payload.placements.map((p) => [p.repoId, p]),
			);
		},
		placementDraftChanged(state, action: PayloadAction<PlacementDraftChange>) {
			const { scope, key, change } = action.payload;
			if (change === null) {
				delete state.drafts[scope]?.[key];
			} else {
				state.drafts[scope] = { ...state.drafts[scope], [key]: change };
			}
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (isEventOfType(event, RUNNER_REPO_PLACEMENT_SET)) {
						const { runner_id, repo_id, mode, folder } = event.payload;
						const runner = state.byRunner[runner_id];
						if (runner) {
							runner[repo_id] = {
								repoId: repo_id,
								mode,
								folder: mode === "folder" ? folder : null,
								check: null,
								checkedAt: null,
							};
						}
						for (const drafts of Object.values(state.drafts)) {
							delete drafts[placementKey(runner_id, repo_id)];
						}
					} else if (isEventOfType(event, RUNNER_REPO_PLACEMENT_CHECKED)) {
						const { runner_id, repo_id, check } = event.payload;
						const runner = state.byRunner[runner_id];
						if (runner) {
							runner[repo_id] = {
								...(runner[repo_id] ?? automatic(repo_id)),
								check,
								checkedAt: event.occurred_at,
							};
						}
					}
				}
			})
			.addCase(viewScopeEnded, (state, action) => {
				delete state.drafts[action.payload];
			})
			.addCase(signedOut, () => initialState);
	},
});

export const { runnerPlacementsLoaded, placementDraftChanged } = placementsSlice.actions;
export const placementsReducer = placementsSlice.reducer;

export interface PlacementsRootState {
	readonly placements: ReturnType<typeof placementsReducer>;
}

export const selectPlacementsByRunner = (state: PlacementsRootState) => state.placements.byRunner;
export const selectPlacementDrafts = (state: PlacementsRootState, scope: string) =>
	state.placements.drafts[scope];
