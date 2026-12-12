/** What the UI remembers about this browser: the sidebar's folds, the thread panel's folds, and whether it is hidden. Stars are the hub's (#654). */
export interface UiPrefs {
	/** Sidebar sections the person folded (`swarms`, `direct`, `channels`), and the Overview's sections (`overview.<section>`). */
	readonly folded: readonly string[];
	/**
	 * Channel ids (`spc_…`) whose threads the sidebar shows under them (#553); folded, so absent, is the default. The
	 * Starred copy of a channel has its own entry, `starred:<spc_…>` (#682), so unfolding one row never unfolds the other.
	 */
	readonly unfolded: readonly string[];
}

/** What a sidebar row's key (and its threads' ids) starts with in the Starred section, which lists spaces a second time (#682). */
export const starredRowPrefix = "starred:";

/** The space id of an entry of `UiPrefs.unfolded`: the key of a Starred copy minus its prefix. */
export const unfoldedSpaceId = (key: string): string =>
	key.startsWith(starredRowPrefix) ? key.slice(starredRowPrefix.length) : key;
