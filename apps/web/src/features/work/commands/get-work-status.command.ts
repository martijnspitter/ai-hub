import { type CommandHandler, defineCommand } from "@/core/commands/command";
import type { IWorkAdapter } from "../adapters/work.adapter";
import { workStatusLoaded } from "../store/work.slice";
import type { WorkStatus } from "../types/work.types";

/** operationId `get_work_status`. */
export const GetWorkStatusCommand = defineCommand<void, WorkStatus>("get_work_status", "remote");

export function createGetWorkStatusHandler(
	adapter: IWorkAdapter,
): CommandHandler<ReturnType<typeof GetWorkStatusCommand>> {
	return async (_command, { dispatch }) => {
		const status = await adapter.getWorkStatus();
		dispatch(workStatusLoaded(status));
		return status;
	};
}
