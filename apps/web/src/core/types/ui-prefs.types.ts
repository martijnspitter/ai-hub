/** What the UI remembers about this browser: the sidebar's stars and folds, the thread panel's folds, and whether it is hidden. */
export interface UiPrefs {
	/** Space ids (`spc_…`) the person starred. */
	readonly starred: readonly string[];
	/** Sidebar sections the person folded (`swarms`, `direct`, `channels`), and the thread panel's groups (`thread-panel.<section>`). */
	readonly folded: readonly string[];
	/** Channel ids (`spc_…`) whose threads the sidebar shows under them (#553); folded, so absent, is the default. */
	readonly unfolded: readonly string[];
}
