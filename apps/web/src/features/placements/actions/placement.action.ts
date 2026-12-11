import { defineAction } from "@/core/actions/action";
import { SetRunnerPlacementCommand } from "../commands/set-runner-placement.command";

/**
 * `settings.runner.placement` (`runnerId`, `repoId`, `mode`: "automatic" or "folder", `folder` with a folder) chooses
 * where one of your runners works in an org repo (#618: "Where your agent works"). It has no key: it is a row's Save,
 * or its switch back to Automatic. Person-only on the hub.
 */
export const placementActions = [
	defineAction({
		id: "settings.runner.placement",
		group: "agent",
		label: "actions.settings.runner.placement",
		where: "global",
		command: ({ data }) => {
			const { runnerId, repoId, mode } = data;
			if (!runnerId || !repoId) {
				return null;
			}
			if (mode === "automatic") {
				return SetRunnerPlacementCommand({ runnerId, repoId, mode, folder: "" });
			}
			return mode === "folder" && data.folder
				? SetRunnerPlacementCommand({ runnerId, repoId, mode, folder: data.folder })
				: null;
		},
	}),
];
