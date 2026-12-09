import { type CommandHandler, defineCommand, idempotencyKeyOf } from "@/core/commands/command";
import type { IPlacementsAdapter } from "../adapters/placements.adapter";
import type { PlacementChoice } from "../types/placements.types";

/**
 * operationId `set_runner_repo_placement` (person-only: an agent can't decide how its owner's computer is used). The
 * choice shows when `runner.repo_placement_set` arrives on the event stream, never from here.
 */
export const SetRunnerPlacementCommand = defineCommand<PlacementChoice, void>(
	"set_runner_repo_placement",
	"remote",
);

export function createSetRunnerPlacementHandler(
	adapter: IPlacementsAdapter,
): CommandHandler<ReturnType<typeof SetRunnerPlacementCommand>> {
	return async (command) => {
		await adapter.setPlacement(command.payload, idempotencyKeyOf(command));
	};
}
