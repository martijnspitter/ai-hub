import type { CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { ChangeRepoDraftCommand } from "../commands/change-repo-draft.command";
import { ListOrgReposCommand } from "../commands/list-org-repos.command";
import { ListRepoPeopleCommand } from "../commands/list-repo-people.command";
import { ListRepoSuggestionsCommand } from "../commands/list-repo-suggestions.command";
import type { OrgRepo, RepoDraft } from "../types/repos.types";

export interface IReposService {
	/** Reads the org's repos. */
	loadKnownRepos(): Promise<CommandResult<OrgRepo[]>>;
	/** Reads what runners report and the org's list doesn't have. */
	loadSuggestions(): Promise<CommandResult<void>>;
	/** Reads the names of the people, to say who added a repo. */
	loadPeople(): Promise<CommandResult<void>>;
	/** The admin typed into the Add form of a view (`null`: it was emptied). */
	changeDraft(scope: string, change: Partial<RepoDraft> | null): Promise<CommandResult<void>>;
}

export const ReposServiceToken = createToken<IReposService>("ReposService");

export class ReposService implements IReposService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadKnownRepos(): Promise<CommandResult<OrgRepo[]>> {
		return this.#bus.execute(ListOrgReposCommand());
	}

	loadSuggestions(): Promise<CommandResult<void>> {
		return this.#bus.execute(ListRepoSuggestionsCommand());
	}

	loadPeople(): Promise<CommandResult<void>> {
		return this.#bus.execute(ListRepoPeopleCommand());
	}

	changeDraft(scope: string, change: Partial<RepoDraft> | null): Promise<CommandResult<void>> {
		return this.#bus.execute(ChangeRepoDraftCommand({ scope, change }));
	}
}
