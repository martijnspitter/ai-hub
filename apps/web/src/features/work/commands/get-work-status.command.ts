import { defineReadCommand } from "@/core/commands/read-command";
import type { IWorkAdapter } from "../adapters/work.adapter";
import { workStatusLoaded } from "../store/work.slice";

/** operationId `get_work_status`. */
export const GetWorkStatusCommand = defineReadCommand({
	type: "get_work_status",
	read: (a: IWorkAdapter) => a.getWorkStatus(),
	store: workStatusLoaded,
	returns: true,
});
