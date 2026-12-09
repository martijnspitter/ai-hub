import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IReposAdapter } from "../adapters/repos.adapter";
import type { AddRepoInput } from "../types/repos.types";

/**
 * operationId `add_repo` (admins, person-only). The repo joins the list when `repo.added` arrives on the event stream,
 * never from here.
 */
export const AddRepoCommand = defineCommand<AddRepoInput, void>("add_repo", "remote");

export function createAddRepoHandler(
	adapter: IReposAdapter,
): CommandHandler<ReturnType<typeof AddRepoCommand>> {
	return async (command) => {
		await adapter.addRepo(command.payload, idempotencyKeyOf(command));
	};
}
