import type { IUiPrefsAdapter } from "@/core/adapters/ui-prefs.adapter";
import { type CommandHandler, defineCommand } from "@/core/commands/command";
import { uiPrefsChanged } from "@/core/store/ui-prefs.slice";
import { foldKeyOf } from "../services/thread-overview.mapper";
import { foldableSections } from "../types/overview.types";

/**
 * Local command: folds every section of the thread details, or opens them all when they are all folded (#549). The
 * Summary above them never folds. One section folds with its header button (`sidebar.toggleSection`).
 */
export const ToggleOverviewSectionsCommand = defineCommand<void, void>(
	"toggle_overview_sections",
	"local",
);

export function createToggleOverviewSectionsHandler(
	prefs: IUiPrefsAdapter,
): CommandHandler<ReturnType<typeof ToggleOverviewSectionsCommand>> {
	return (_command, { dispatch }) => {
		dispatch(uiPrefsChanged(prefs.toggleSections(foldableSections.map(foldKeyOf))));
	};
}
