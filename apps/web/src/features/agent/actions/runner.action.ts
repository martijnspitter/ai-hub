import { defineAction } from "@/core/actions/action";
import { SetRunnerSettingsCommand } from "../commands/set-runner-settings.command";

/**
 * `settings.runner.keepAwake` (`runnerId`, `keepAwake`: "true" or "false") turns a runner's keep-awake setting on or
 * off (#597). It has no key: it is a switch on the runner's line.
 */
export const runnerActions = [
	defineAction({
		id: "settings.runner.keepAwake",
		group: "agent",
		label: "actions.settings.runner.keepAwake",
		where: "global",
		command: ({ data }) =>
			data.runnerId
				? SetRunnerSettingsCommand({
						runnerId: data.runnerId,
						keepAwake: data.keepAwake === "true",
					})
				: null,
	}),
];
