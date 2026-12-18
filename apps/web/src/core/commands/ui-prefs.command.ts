import type { IUiPrefsAdapter } from "../adapters/ui-prefs.adapter";
import { uiPrefsChanged } from "../store/ui-prefs.slice";
import { type CommandHandler, defineCommand } from "./command";

/** Local command: reads the sidebar's preferences of this browser into the store. */
export const LoadUiPrefsCommand = defineCommand<void, void>("load_ui_prefs", "local");

/** The section whose fold means the thread's details panel is hidden beside the thread (from `xl`, #546). */
export const overviewPref = "overview";

/** The section whose fold means this browser draws diffs split, side by side (#443); absent, unified. */
export const diffSplitPref = "diff.split";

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
