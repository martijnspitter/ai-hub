/** What the UI remembers about this browser: the sidebar's folds, the thread panel's folds, and whether it is hidden. Stars are the hub's (#654). */
export interface UiPrefs {
	/** Sidebar sections the person folded (`swarms`, `direct`, `channels`), and the Overview's sections (`overview.<section>`). */
	readonly folded: readonly string[];
	/** Channel ids (`spc_…`) whose threads the sidebar shows under them (#553); folded, so absent, is the default. */
	readonly unfolded: readonly string[];
}
