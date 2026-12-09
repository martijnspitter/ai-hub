import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { OrgRepo, RepoSuggestion } from "../../types/repos.types";
import {
	orgReposLoaded,
	repoDraftChanged,
	repoPeopleLoaded,
	repoRemovalChanged,
	repoSuggestionsLoaded,
	reposReducer,
	selectKnownRepos,
	selectRepoDraft,
	selectRepoRemoval,
} from "../repos.slice";

const web: OrgRepo = {
	id: "repo_web",
	remote: "github.com/acme/web-app",
	name: "Web app",
	defaultBranch: "main",
	addedBy: "usr_anna",
	addedAt: "2026-12-01T10:00:00Z",
};
const api: OrgRepo = { ...web, id: "repo_api", remote: "github.com/acme/api", name: "API" };
const suggestion = (remote: string): RepoSuggestion => ({
	remote,
	reportedBy: [{ id: "agt_anna", name: "Anna's agent" }],
});

let seq = 0;
const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const event = (type: string, payload: HubEvent["payload"]): HubEvent => ({
	seq: ++seq,
	id: `evt_${seq}`,
	type,
	occurred_at: "2026-12-02T09:00:00Z",
	actor: anna,
	subject: "repo:repo_x",
	payload,
});
const added = (repo: OrgRepo, addedBy = "usr_anna") =>
	event("repo.added", {
		repo_id: repo.id,
		remote: repo.remote,
		name: repo.name,
		default_branch: repo.defaultBranch,
		added_by: addedBy,
	});
const removed = (repo: OrgRepo) =>
	event("repo.removed", { repo_id: repo.id, remote: repo.remote, removed_by: "usr_anna" });

const start = () => reposReducer(undefined, { type: "init" });
const known = (state: ReturnType<typeof start>) => selectKnownRepos({ repos: state });

describe("repos slice", () => {
	it("starts unread, keeps what was read and forgets it on sign out", () => {
		expect(start().repos).toBeNull();
		expect(known(start())).toBeNull();
		const read = reposReducer(start(), orgReposLoaded([web]));
		expect(known(read)).toEqual(["github.com/acme/web-app"]);
		expect(reposReducer(read, signedOut()).repos).toBeNull();
	});

	it("adds a repo when repo.added arrives, and a repeat changes nothing", () => {
		let state = reposReducer(start(), orgReposLoaded([web]));
		state = reposReducer(state, eventsReceived([added(api)]));
		expect(known(state)).toEqual(["github.com/acme/web-app", "github.com/acme/api"]);
		expect(state.repos?.[1]).toMatchObject({ name: "API", addedAt: "2026-12-02T09:00:00Z" });
		state = reposReducer(state, eventsReceived([added(api)]));
		expect(state.repos).toHaveLength(2);
	});

	it("takes a repo off the list when repo.removed arrives", () => {
		let state = reposReducer(start(), orgReposLoaded([web, api]));
		state = reposReducer(state, eventsReceived([removed(web)]));
		expect(known(state)).toEqual(["github.com/acme/api"]);
	});

	it("ignores repo events before the list was read: the read brings them", () => {
		const state = reposReducer(start(), eventsReceived([added(web)]));
		expect(state.repos).toBeNull();
	});

	it("a suggestion that was added is no longer one; a removal asks for the suggestions again", () => {
		let state = reposReducer(
			start(),
			repoSuggestionsLoaded([suggestion(web.remote), suggestion(api.remote)]),
		);
		state = reposReducer(state, eventsReceived([added(web)]));
		expect(state.suggestions?.map((s) => s.remote)).toEqual([api.remote]);
		expect(state.suggestionsStale).toBe(0);
		state = reposReducer(state, eventsReceived([removed(web)]));
		expect(state.suggestionsStale).toBe(1);
	});

	it("knows who added a repo, from the read and from the event, and follows a rename", () => {
		let state = reposReducer(start(), repoPeopleLoaded([{ id: "usr_bob", name: "Bob" }]));
		state = reposReducer(state, orgReposLoaded([]));
		state = reposReducer(state, eventsReceived([added(web)]));
		expect(state.people).toEqual({ usr_bob: "Bob", usr_anna: "Anna" });
		state = reposReducer(
			state,
			eventsReceived([
				event("user.profile_updated", { user_id: "usr_anna", display_name: "Anna S" }),
			]),
		);
		expect(state.people.usr_anna).toBe("Anna S");
	});

	it("keeps a form and a pending removal per view, and drops them when the view ends", () => {
		let state = reposReducer(start(), repoDraftChanged({ scope: "s1", change: { remote: "x/y" } }));
		state = reposReducer(state, repoDraftChanged({ scope: "s1", change: { name: "Why" } }));
		expect(selectRepoDraft({ repos: state }, "s1")).toEqual({
			remote: "x/y",
			name: "Why",
			defaultBranch: "",
		});
		expect(selectRepoDraft({ repos: state }, "s2").remote).toBe("");
		state = reposReducer(
			state,
			repoRemovalChanged({
				scope: "s1",
				removal: { id: "repo_web", remote: web.remote, label: "w" },
			}),
		);
		expect(selectRepoRemoval({ repos: state }, "s1")?.id).toBe("repo_web");
		expect(
			selectRepoDraft(
				{ repos: reposReducer(state, repoDraftChanged({ scope: "s1", change: null })) },
				"s1",
			).remote,
		).toBe("");
		state = reposReducer(state, viewScopeEnded("s1"));
		expect(selectRepoRemoval({ repos: state }, "s1")).toBeNull();
		expect(selectRepoDraft({ repos: state }, "s1").remote).toBe("");
	});
});
