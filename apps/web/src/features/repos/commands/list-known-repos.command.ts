import { defineReadCommand } from "@/core/commands/read-command";
import type { IReposAdapter } from "../adapters/repos.adapter";
import { knownReposLoaded } from "../store/repos.slice";

/**
 * Reads the repos the hub knows (the profiles directory's `list_agents`: the hub has no list of repos of its own, and a
 * repo is known when some runner reported it, which is what every agent's profile derives its repos from).
 */
export const ListKnownReposCommand = defineReadCommand({
	type: "list_known_repos",
	read: (a: IReposAdapter) => a.listKnownRepos(),
	store: knownReposLoaded,
	returns: true,
});
