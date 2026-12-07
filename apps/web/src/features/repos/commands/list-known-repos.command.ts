import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IReposAdapter } from "../adapters/repos.adapter";
import { knownReposLoaded } from "../store/repos.slice";

/**
 * Reads the repos the hub knows (the profiles directory's `list_agents`: the hub has no list of repos of its own, and a
 * repo is known when some runner reported it, which is what every agent's profile derives its repos from).
 */
export const ListKnownReposCommand = defineCommand<void, string[]>("list_known_repos", "remote");

export function createListKnownReposHandler(
	adapter: IReposAdapter,
): CommandHandler<ReturnType<typeof ListKnownReposCommand>> {
	return async (_command, { dispatch }) => {
		const repos = await adapter.listKnownRepos();
		dispatch(knownReposLoaded(repos));
		return repos;
	};
}
