import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";
import type { AddRepoInput, OrgRepo, RepoSuggestion } from "../types/repos.types";

export interface IReposAdapter {
	/** The org's repos (`list_repos`, active only: the ones an admin added and didn't remove), all pages. */
	listOrgRepos(): Promise<OrgRepo[]>;
	/** The repos runners report that the org's list doesn't have, with the agents that report them (`list_repo_suggestions`). */
	listRepoSuggestions(): Promise<RepoSuggestion[]>;
	/** Everyone in the org by id and name (`list_users`), to say who added a repo. */
	listPeople(): Promise<{ id: string; name: string }[]>;
	/** Puts a repo on the list (`add_repo`, admins); it arrives as `repo.added`. */
	addRepo(input: AddRepoInput, key: string): Promise<void>;
	/** Takes a repo off the list (`remove_repo`, admins); it arrives as `repo.removed`. */
	removeRepo(id: string): Promise<void>;
}

export const ReposAdapterToken = createToken<IReposAdapter>("ReposAdapter");

/** A generous page size; every list is walked to its end anyway. */
const PAGE_SIZE = 200;

/** Walks a cursor-paginated list to its end. */
async function allPages<T>(
	page: (after: string | undefined) => Promise<{ data: T[]; next_cursor?: string | null }>,
): Promise<T[]> {
	const out: T[] = [];
	let after: string | undefined;
	do {
		const result = await page(after);
		out.push(...result.data);
		after = result.next_cursor ?? undefined;
	} while (after);
	return out;
}

export function createReposAdapter(client: HubApiClient): IReposAdapter {
	return {
		async listOrgRepos() {
			const repos = await allPages((after) =>
				unwrap(
					client.GET("/repos", {
						params: { query: after ? { limit: PAGE_SIZE, after } : { limit: PAGE_SIZE } },
					}),
				),
			);
			return repos.map((repo) => ({
				id: repo.id,
				remote: repo.remote,
				name: repo.name,
				defaultBranch: repo.default_branch,
				addedBy: repo.added_by ?? "",
				addedAt: repo.added_at,
			}));
		},
		async listRepoSuggestions() {
			const suggestions = await allPages((after) =>
				unwrap(
					client.GET("/repos/suggestions", {
						params: { query: after ? { limit: PAGE_SIZE, after } : { limit: PAGE_SIZE } },
					}),
				),
			);
			return suggestions.map((suggestion) => ({
				remote: suggestion.remote,
				reportedBy: suggestion.reported_by.map((actor) => ({
					id: actor.id,
					name: actor.display_name,
				})),
			}));
		},
		async listPeople() {
			const users = await allPages((after) =>
				unwrap(
					client.GET("/users", {
						params: { query: after ? { limit: PAGE_SIZE, after } : { limit: PAGE_SIZE } },
					}),
				),
			);
			return users.map((user) => ({ id: user.id, name: user.display_name }));
		},
		async addRepo(input, key) {
			await unwrap(
				client.POST("/admin/repos", {
					params: { header: { "Idempotency-Key": key } },
					body: {
						remote: input.remote,
						...(input.name ? { name: input.name } : {}),
						...(input.defaultBranch ? { default_branch: input.defaultBranch } : {}),
					},
				}),
			);
		},
		async removeRepo(id) {
			await unwrap(client.DELETE("/admin/repos/{repo}", { params: { path: { repo: id } } }));
		},
	};
}
