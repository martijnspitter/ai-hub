import { createAction, createSelector, createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { nameChangeOf } from "@/core/store/name-changes";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { OrgRepo, RepoDraft, RepoRemoval, RepoSuggestion } from "../types/repos.types";
import { REPO_ADDED, REPO_REMOVED } from "./repos-events";

/** The form of a Repos page changed: `change` is merged into what was typed. */
export interface RepoDraftChange {
	readonly scope: string;
	/** `null` empties the form (the repo was added). */
	readonly change: Partial<RepoDraft> | null;
}

/** An admin is asked to confirm a removal (`removal`), or the question went away (`null`). */
export interface RepoRemovalChange {
	readonly scope: string;
	readonly removal: RepoRemoval | null;
}

interface ReposState {
	/** The org's repos, oldest first (active only); null before the first read. */
	readonly repos: OrgRepo[] | null;
	/** What runners report and the list doesn't have; null before the first read. */
	readonly suggestions: RepoSuggestion[] | null;
	/** How many removals arrived: a removed repo may be a suggestion again, so the page reads the suggestions once more. */
	readonly suggestionsStale: number;
	/** Names of the people who added repos, by user id. */
	readonly people: Record<string, string>;
	readonly drafts: Record<string, RepoDraft>;
	readonly removals: Record<string, RepoRemoval>;
}

const initialState: ReposState = {
	repos: null,
	suggestions: null,
	suggestionsStale: 0,
	people: {},
	drafts: {},
	removals: {},
};

const emptyDraft: RepoDraft = { remote: "", name: "", defaultBranch: "" };

/** `list_repo_people` answered. */
export const repoPeopleLoaded =
	createAction<readonly { id: string; name: string }[]>("repos/peopleLoaded");

// The org's list is seeded by `list_repos` and kept live by `repo.added` and `repo.removed`: a snapshot can be older
// than an event that overtook it, so a repo the events brought stays unless a later read says otherwise.
const reposSlice = createSlice({
	name: "repos",
	initialState,
	reducers: {
		orgReposLoaded(state, action: PayloadAction<OrgRepo[]>) {
			state.repos = action.payload;
		},
		repoSuggestionsLoaded(state, action: PayloadAction<RepoSuggestion[]>) {
			state.suggestions = action.payload;
		},
		repoDraftChanged(state, action: PayloadAction<RepoDraftChange>) {
			const { scope, change } = action.payload;
			if (change === null) {
				delete state.drafts[scope];
			} else {
				state.drafts[scope] = { ...(state.drafts[scope] ?? emptyDraft), ...change };
			}
		},
		repoRemovalChanged(state, action: PayloadAction<RepoRemovalChange>) {
			const { scope, removal } = action.payload;
			if (removal === null) {
				delete state.removals[scope];
			} else {
				state.removals[scope] = removal;
			}
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(repoPeopleLoaded, (state, action) => {
				for (const person of action.payload) {
					state.people[person.id] = person.name;
				}
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					const rename = nameChangeOf(event);
					if (rename?.kind === "user" && rename.userId in state.people) {
						state.people[rename.userId] = rename.displayName;
					} else if (isEventOfType(event, REPO_ADDED)) {
						const { repo_id, remote, name, default_branch, added_by } = event.payload;
						const repo: OrgRepo = {
							id: repo_id,
							remote,
							name,
							defaultBranch: default_branch,
							addedBy: added_by,
							addedAt: event.occurred_at,
						};
						if (state.repos) {
							const at = state.repos.findIndex((known) => known.id === repo_id);
							if (at < 0) {
								state.repos.push(repo);
							} else {
								state.repos[at] = repo;
							}
						}
						if (state.suggestions) {
							state.suggestions = state.suggestions.filter((s) => s.remote !== remote);
						}
						if (event.actor.id === added_by) {
							state.people[added_by] = event.actor.display_name;
						}
					} else if (isEventOfType(event, REPO_REMOVED)) {
						if (state.repos) {
							state.repos = state.repos.filter((known) => known.id !== event.payload.repo_id);
						}
						state.suggestionsStale += 1;
					}
				}
			})
			.addCase(viewScopeEnded, (state, action) => {
				delete state.drafts[action.payload];
				delete state.removals[action.payload];
			})
			.addCase(signedOut, () => initialState);
	},
});

export const { orgReposLoaded, repoSuggestionsLoaded, repoDraftChanged, repoRemovalChanged } =
	reposSlice.actions;
export const reposReducer = reposSlice.reducer;

export interface ReposRootState {
	readonly repos: ReturnType<typeof reposReducer>;
}

export const selectOrgRepos = (state: ReposRootState) => state.repos.repos;
export const selectRepoSuggestions = (state: ReposRootState) => state.repos.suggestions;
export const selectSuggestionsStale = (state: ReposRootState) => state.repos.suggestionsStale;
export const selectRepoPeople = (state: ReposRootState) => state.repos.people;
export const selectRepoDraft = (state: ReposRootState, scope: string) =>
	state.repos.drafts[scope] ?? emptyDraft;
export const selectRepoRemoval = (state: ReposRootState, scope: string) =>
	state.repos.removals[scope] ?? null;

/** The remotes on the org's list, for the pickers; null before the list was read. */
export const selectKnownRepos = createSelector([selectOrgRepos], (repos) =>
	repos ? repos.map((repo) => repo.remote) : null,
);
