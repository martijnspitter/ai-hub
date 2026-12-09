import { defineReadCommand } from "@/core/commands/read-command";
import type { IReposAdapter } from "../adapters/repos.adapter";
import { repoSuggestionsLoaded } from "../store/repos.slice";

/** operationId `list_repo_suggestions`: what runners report and the org's list doesn't have, with who reports it. */
export const ListRepoSuggestionsCommand = defineReadCommand({
	type: "list_repo_suggestions",
	read: (a: IReposAdapter) => a.listRepoSuggestions(),
	store: repoSuggestionsLoaded,
});
