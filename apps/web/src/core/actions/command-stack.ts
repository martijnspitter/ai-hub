// The command centre's navigation stack (#403, Raycast-style): `push` drills into a view, `back` comes back, and the
// typed text goes with the person: it is carried into a pushed view, and going back gives the view below the text it
// had. The root is always under the views (#687): there is no view you can't go back from. Pure.

export interface StackEntry {
	/** A registered command view's id. */
	readonly view: string;
	/** The accessory option the person chose in this view; null until they do (the view's default). */
	readonly accessory: string | null;
	/** The text the level below had when this view opened: going back gives it back. */
	readonly below: string;
	/** What a form view acts on (`<extension>/<command>`), carried by the push that opened it; absent for a list view. */
	readonly param?: string;
}

export interface CommandStack {
	/** The views on top of the root, oldest first; none at the root. */
	readonly entries: readonly StackEntry[];
	readonly query: string;
}

export const emptyStack: CommandStack = { entries: [], query: "" };

/** Opens at the root, or in `view` on top of an empty root (as if pushed from it). The text starts as given. */
export function openStack(view: string | null, query = ""): CommandStack {
	return { entries: view === null ? [] : [{ view, accessory: null, below: "" }], query };
}

/** Drills into `view`. `query` replaces the text, which is carried over otherwise; `param` is what a form view acts on. */
export function push(
	stack: CommandStack,
	view: string,
	query?: string,
	param?: string,
): CommandStack {
	const entry: StackEntry = { view, accessory: null, below: stack.query };
	return {
		entries: [...stack.entries, param === undefined ? entry : { ...entry, param }],
		query: query ?? stack.query,
	};
}

/** Back one view, to the text the view below had. At the root there is nothing to go back to. */
export function back(stack: CommandStack): CommandStack {
	const left = stack.entries.at(-1);
	return left === undefined ? stack : { entries: stack.entries.slice(0, -1), query: left.below };
}

export function setQuery(stack: CommandStack, query: string): CommandStack {
	return { ...stack, query };
}

/** The accessory option chosen in the view on top. */
export function setAccessory(stack: CommandStack, option: string): CommandStack {
	const top = stack.entries.at(-1);
	return top === undefined
		? stack
		: { ...stack, entries: [...stack.entries.slice(0, -1), { ...top, accessory: option }] };
}

export function top(stack: CommandStack): StackEntry | null {
	return stack.entries.at(-1) ?? null;
}

/** `Esc`: back one view, and says when it is at the root (the command centre closes). */
export function escapeStack(stack: CommandStack): { stack: CommandStack; close: boolean } {
	return stack.entries.length === 0 ? { stack, close: true } : { stack: back(stack), close: false };
}
