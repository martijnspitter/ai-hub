import { defineReadCommand } from "@/core/commands/read-command";
import type { ISwarmsAdapter } from "../adapters/swarms.adapter";
import { swarmListLoaded } from "../store/swarms.slice";

/** operationId `list_swarms`: your agent's live and archived swarms. */
export const ListSwarmsCommand = defineReadCommand({
	type: "list_swarms",
	read: (a: ISwarmsAdapter) => a.listSwarms(),
	store: swarmListLoaded,
	returns: true,
});
