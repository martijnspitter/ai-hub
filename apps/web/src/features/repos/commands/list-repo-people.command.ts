import { defineReadCommand } from "@/core/commands/read-command";
import type { IReposAdapter } from "../adapters/repos.adapter";
import { repoPeopleLoaded } from "../store/repos.slice";

/** operationId `list_users`, read here only for the names of the admins who added the repos on the list. */
export const ListRepoPeopleCommand = defineReadCommand({
	type: "list_repo_people",
	read: (a: IReposAdapter) => a.listPeople(),
	store: repoPeopleLoaded,
});
