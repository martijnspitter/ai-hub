/** How the selection of a list changes: one step, to an end, or to an item (a click, or focus arriving in it). */
export type SelectionMove = "next" | "previous" | "first" | "last" | "set" | "clear";

export interface SelectionChange {
	readonly scope: string;
	readonly move: SelectionMove;
	/** The list's items in the order they are shown. */
	readonly ids: readonly string[];
	/** The item to select, for `set`. */
	readonly id?: string | undefined;
}
