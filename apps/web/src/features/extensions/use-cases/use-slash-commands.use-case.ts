import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import { argumentsViewId } from "../extensions.feature";
import { toRunContext } from "../services/run-context.mapper";
import {
	needsReferencePick,
	parseSlash,
	type SlashSuggestion,
	suggestCommands,
} from "../services/slash.mapper";
import { useExtensionCommands } from "./use-extension-commands.use-case";

/**
 * Extension commands in the composer (#668): `/` at the start offers them, and a line that is one (`/gate 430`) runs it
 * in the thread instead of posting. `threadId` is the thread the composer replies in, null while it starts a new one
 * (a command needs a thread: that says so and the text stays). `onRan` clears the draft once it ran. A bare `/review`
 * whose pull request isn't given opens its form in the command centre instead, offering the thread's (#732).
 */
export function useSlashCommands(threadId: string | null, onRan: () => void) {
	const actions = useInjected(ActionServiceToken);
	const { commands } = useExtensionCommands().viewModel;
	return {
		viewModel: { commands },
		handlers: {
			suggest: (prefix: string): SlashSuggestion[] => suggestCommands(commands, prefix),
			/** Runs the line when it is one of your commands; false when it is not, so it posts as the text it is. */
			run: (text: string): boolean => {
				const run = parseSlash(text, commands);
				if (!run) {
					return false;
				}
				if (threadId !== null && needsReferencePick(run)) {
					const param = `${run.command.extensionId}/${run.command.id}`;
					void actions
						.runById("commandCentre.open", contextOf({}))
						.then(() =>
							actions.runById(
								"commandCentre.push",
								contextOf({ view: argumentsViewId, query: "", param }),
							),
						);
					onRan();
					return true;
				}
				void actions.runById(
					"extensions.run",
					contextOf(
						toRunContext({
							extensionId: run.command.extensionId,
							commandId: run.command.id,
							threadId: threadId ?? "",
							args: run.args,
						}),
					),
				);
				if (threadId !== null) {
					onRan();
				}
				return true;
			},
		},
	};
}
