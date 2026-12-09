import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IReposAdapter } from "../adapters/repos.adapter";

/**
 * operationId `remove_repo` (admins, person-only). The repo leaves the list when `repo.removed` arrives on the event
 * stream, never from here.
 */
export const RemoveRepoCommand = defineCommand<{ readonly id: string }, void>(
	"remove_repo",
	"remote",
);

export function createRemoveRepoHandler(
	adapter: IReposAdapter,
): CommandHandler<ReturnType<typeof RemoveRepoCommand>> {
	return async (command) => {
		await adapter.removeRepo(command.payload.id);
	};
}
