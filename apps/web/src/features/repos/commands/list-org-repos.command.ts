import { defineReadCommand } from "@/core/commands/read-command";
import type { IReposAdapter } from "../adapters/repos.adapter";
import { orgReposLoaded } from "../store/repos.slice";

/**
 * Reads the org's repos (`list_repos`, active ones): what channels, threads and the repo cascade pick from, and what
 * Settings → Hub → Repos lists. What runners report and no admin added is only a suggestion and would be refused
 * (422 `unknown_repo`).
 */
export const ListOrgReposCommand = defineReadCommand({
	type: "list_org_repos",
	read: (a: IReposAdapter) => a.listOrgRepos(),
	store: orgReposLoaded,
	returns: true,
});
