/** The overlays of the keyboard system: the command centre (search) and the keyboard help. One at a time. */
export type CommandCentrePanel = "search" | "help";

export interface CommandCentreChange {
	/** Opens a panel (with an empty search) or, with null, closes it. */
	readonly panel?: CommandCentrePanel | null;
	readonly query?: string;
}

/** Somewhere to go: a channel, a direct conversation, a thread, a person or an agent. */
export interface Place {
	/** `place:<path>`: also what the recents remember. */
	readonly id: string;
	readonly kind: "channel" | "conversation" | "thread" | "person" | "agent";
	readonly label: string;
	/** A second line: the topic, the handle, the space a thread is in. */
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

export interface KeyboardHelpRowViewModel {
	readonly id: string;
	readonly label: string;
	readonly keys: readonly string[];
}

export interface KeyboardHelpSectionViewModel {
	readonly where: string;
	readonly label: string;
	readonly rows: readonly KeyboardHelpRowViewModel[];
}
