import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";

export interface IReposAdapter {
	/** The org's repos (`list_repos`, active only: the ones an admin added and didn't remove), as remotes, all pages. */
	listOrgRepos(): Promise<string[]>;
}

export const ReposAdapterToken = createToken<IReposAdapter>("ReposAdapter");

/** A generous page size; the list is walked to its end anyway. */
const PAGE_SIZE = 200;

export function createReposAdapter(client: HubApiClient): IReposAdapter {
	return {
		async listOrgRepos() {
			const remotes: string[] = [];
			let after: string | undefined;
			do {
				const page = await unwrap(
					client.GET("/repos", {
						params: { query: after ? { limit: PAGE_SIZE, after } : { limit: PAGE_SIZE } },
					}),
				);
				remotes.push(...page.data.map((repo) => repo.remote));
				after = page.next_cursor ?? undefined;
			} while (after);
			return remotes;
		},
	};
}
