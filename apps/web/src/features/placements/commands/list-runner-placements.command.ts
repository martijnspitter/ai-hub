import { defineReadCommand } from "@/core/commands/read-command";
import type { IPlacementsAdapter } from "../adapters/placements.adapter";
import { runnerPlacementsLoaded } from "../store/placements.slice";

/** operationId `list_runner_repo_placements`: where one of your runners works in each org repo, kept per runner. */
export const ListRunnerPlacementsCommand = defineReadCommand({
	type: "list_runner_repo_placements",
	read: (a: IPlacementsAdapter, payload: { readonly runnerId: string }) =>
		a.listPlacements(payload.runnerId),
	store: (placements, payload) =>
		runnerPlacementsLoaded({ runnerId: payload.runnerId, placements }),
});
