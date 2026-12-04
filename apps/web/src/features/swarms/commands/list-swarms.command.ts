import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { ISwarmsAdapter } from "../adapters/swarms.adapter";
import { swarmListLoaded } from "../store/swarms.slice";
import type { SwarmList } from "../types/swarms.types";

/** operationId `list_swarms`: your agent's live and archived swarms. */
export const ListSwarmsCommand = defineCommand<void, SwarmList>("list_swarms", "remote");

export function createListSwarmsHandler(
	adapter: ISwarmsAdapter,
): CommandHandler<ReturnType<typeof ListSwarmsCommand>> {
	return async (_command, { dispatch }) => {
		const list = await adapter.listSwarms();
		dispatch(swarmListLoaded(list));
		return list;
	};
}
