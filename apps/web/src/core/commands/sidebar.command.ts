import type { ISidebarPrefsAdapter } from "../adapters/sidebar-prefs.adapter";
import { sidebarPrefsChanged } from "../store/sidebar.slice";
import { type CommandHandler, defineCommand } from "./command";

/** Local command: reads the sidebar's preferences of this browser into the store. */
export const LoadSidebarPrefsCommand = defineCommand<void, void>("load_sidebar_prefs", "local");

/** Local command: stars a space or takes its star off (docs/design/05, C's rule). */
export const ToggleStarCommand = defineCommand<{ readonly spaceId: string }, void>(
	"toggle_star",
	"local",
);

/** Local command: folds a sidebar section or opens it again. */
export const ToggleSectionCommand = defineCommand<{ readonly section: string }, void>(
	"toggle_section",
	"local",
);

export function createLoadSidebarPrefsHandler(
	prefs: ISidebarPrefsAdapter,
): CommandHandler<ReturnType<typeof LoadSidebarPrefsCommand>> {
	return (_command, { dispatch }) => {
		dispatch(sidebarPrefsChanged(prefs.read()));
	};
}

export function createToggleStarHandler(
	prefs: ISidebarPrefsAdapter,
): CommandHandler<ReturnType<typeof ToggleStarCommand>> {
	return (command, { dispatch }) => {
		dispatch(sidebarPrefsChanged(prefs.toggleStar(command.payload.spaceId)));
	};
}

export function createToggleSectionHandler(
	prefs: ISidebarPrefsAdapter,
): CommandHandler<ReturnType<typeof ToggleSectionCommand>> {
	return (command, { dispatch }) => {
		dispatch(sidebarPrefsChanged(prefs.toggleSection(command.payload.section)));
	};
}
