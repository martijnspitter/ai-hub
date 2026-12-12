/** The overlays of the keyboard system: the command centre (search) and the keyboard help. One at a time. */
export type CommandCentrePanel = "search" | "help";

export interface CommandCentreChange {
	/** Opens a panel (with an empty search) or, with null, closes it. */
	readonly panel?: CommandCentrePanel | null;
	/** With `panel: "search"`: opens in this view (a registered command view's id) instead of at the root. */
	readonly view?: string;
	readonly query?: string;
	/** Drills into a view, carrying the typed text over (or replacing it with `query`). */
	readonly push?: { readonly view: string; readonly query?: string; readonly param?: string };
	/** `Backspace` in an empty box, the back button: back one view, to the text it had; nothing at the root (#687). */
	readonly back?: boolean;
	/** `Esc`: back one view, or closes at the root. */
	readonly escape?: boolean;
	/** The accessory option chosen in the view on top. */
	readonly accessory?: string;
	/** The item the list highlights (a view's item id), for `↵`, `⌘↵` and `⌘K`. */
	readonly highlighted?: string | null;
	/** Shows or hides the action panel (`⌘K`) of the highlighted item. */
	readonly actions?: boolean;
	/** With `panel: null`: an item ran, so the next opening starts at the root instead of resuming (#648). */
	readonly reset?: boolean;
	/** Stamped by the handler (the reducer stays pure): when this happened, in epoch milliseconds. */
	readonly at?: number;
	/** Stamped by the handler: the registered views that survive a close (`resumable`), the rest are dropped on restore. */
	readonly resumable?: readonly string[];
}

/** Somewhere to go: a channel, a direct conversation, a person or an agent. */
export interface Place {
	/** `place:<path>`: also what the recents remember. */
	readonly id: string;
	readonly kind: "channel" | "conversation" | "person" | "agent";
	readonly label: string;
	/** A second line: the topic, the handle, the space it is in. */
	readonly hint: string;
	readonly path: string;
}

export interface CommandCentreItemViewModel {
	/** `action:<id>` or `place:<path>`. */
	readonly id: string;
	readonly label: string;
	/** What it is, as the list shows it: the keys of an action, the kind and place of a place. */
	readonly hint: string;
	/** The chords of the action's keybinding, one key cap each. */
	readonly keys: readonly string[];
}

export interface CommandCentreGroupViewModel {
	/** The list needs one value per group; `group.<kind>`. */
	readonly value: string;
	readonly label: string;
	readonly items: readonly CommandCentreItemViewModel[];
}

interface KeyboardHelpRowViewModel {
	readonly id: string;
	readonly label: string;
	readonly keys: readonly string[];
	/** Where its keys work, when that isn't everywhere ("In a thread"); empty otherwise. */
	readonly where: string;
}

export interface KeyboardHelpSectionViewModel {
	/** The action group. */
	readonly group: string;
	readonly label: string;
	readonly rows: readonly KeyboardHelpRowViewModel[];
}

export interface CommandViewRowViewModel {
	readonly id: string;
	readonly label: string;
	readonly hint: string;
}

/** An entry of the action panel (`⌘K`): what the highlighted item offers, with its keys. */
export interface CommandViewActionViewModel {
	/** Where it is in `[primary, secondary, ...more]`. */
	readonly index: number;
	readonly label: string;
	readonly keys: readonly string[];
}

/** What a view says instead of rows: nothing typed yet (with its help), nothing found, loading, failed. */
export interface CommandViewNoticeViewModel {
	readonly kind: "idle" | "empty" | "loading" | "failed";
	/** A failure is announced at once; the rest is a status. */
	readonly role: "alert" | "status";
	readonly title: string;
	readonly help: readonly string[];
}
