import { type HubApiClient, unwrap } from "@/core/adapters/hub-api.adapter";
import { createToken } from "@/core/di/container";

export interface IReposAdapter {
	/** The repos the hub knows: the ones any active agent's runners report (`list_agents`, the first page). */
	listKnownRepos(): Promise<string[]>;
}

export const ReposAdapterToken = createToken<IReposAdapter>("ReposAdapter");

export function createReposAdapter(client: HubApiClient): IReposAdapter {
	return {
		async listKnownRepos() {
			const page = await unwrap(client.GET("/agents", { params: { query: { limit: 200 } } }));
			return page.data.flatMap((profile) => profile.repos);
		},
	};
}
