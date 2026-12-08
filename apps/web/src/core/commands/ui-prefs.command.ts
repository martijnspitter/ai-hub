import type { IUiPrefsAdapter } from "../adapters/ui-prefs.adapter";
import { uiPrefsChanged } from "../store/ui-prefs.slice";
import { type CommandHandler, defineCommand } from "./command";

/** Local command: reads the sidebar's preferences of this browser into the store. */
export const LoadUiPrefsCommand = defineCommand<void, void>("load_ui_prefs", "local");

/** Local command: stars a space or takes its star off (docs/design/05, C's rule). */
export const ToggleStarCommand = defineCommand<{ readonly spaceId: string }, void>(
	"toggle_star",
	"local",
);

/** The section whose fold means the thread's details panel is hidden beside the thread (from `xl`, #546). */
export const threadPanelPref = "thread-panel";

/** Local command: folds a sidebar section or opens it again. */
export const ToggleSectionCommand = defineCommand<{ readonly section: string }, void>(
	"toggle_section",
	"local",
);

/** Local command: shows a channel's threads under it in the sidebar, or hides them (#553). */
export const ShowChannelThreadsCommand = defineCommand<
	{ readonly channelId: string; readonly unfolded: boolean },
	void
>("show_channel_threads", "local");

export function createLoadUiPrefsHandler(
	prefs: IUiPrefsAdapter,
): CommandHandler<ReturnType<typeof LoadUiPrefsCommand>> {
	return (_command, { dispatch }) => {
		dispatch(uiPrefsChanged(prefs.read()));
	};
}

export function createToggleStarHandler(
	prefs: IUiPrefsAdapter,
): CommandHandler<ReturnType<typeof ToggleStarCommand>> {
	return (command, { dispatch }) => {
		dispatch(uiPrefsChanged(prefs.toggleStar(command.payload.spaceId)));
	};
}

export function createToggleSectionHandler(
	prefs: IUiPrefsAdapter,
): CommandHandler<ReturnType<typeof ToggleSectionCommand>> {
	return (command, { dispatch }) => {
		dispatch(uiPrefsChanged(prefs.toggleSection(command.payload.section)));
	};
}

export function createShowChannelThreadsHandler(
	prefs: IUiPrefsAdapter,
): CommandHandler<ReturnType<typeof ShowChannelThreadsCommand>> {
	return (command, { dispatch }) => {
		dispatch(
			uiPrefsChanged(prefs.setUnfolded(command.payload.channelId, command.payload.unfolded)),
		);
	};
}
