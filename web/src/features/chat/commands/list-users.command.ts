import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IChatAdapter } from "../adapters/chat.adapter";
import { peopleLoaded } from "../store/snapshots";

/** operationId `list_users`: who can be @mentioned or talked to. */
export const ListUsersCommand = defineCommand<void, void>("list_users", "remote");

export function createListUsersHandler(
	adapter: IChatAdapter,
): CommandHandler<ReturnType<typeof ListUsersCommand>> {
	return async (_command, { dispatch }) => {
		dispatch(peopleLoaded(await adapter.listUsers()));
	};
}
