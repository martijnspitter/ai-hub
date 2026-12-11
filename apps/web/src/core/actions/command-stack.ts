// The command centre's navigation stack (#403, Raycast-style): `push` drills into a view, `pop` comes back, and the
// typed text goes with the person: it is carried into a pushed view and kept when one is popped. Pure; it lives only
// while the command centre is open.

export interface StackEntry {
	/** A registered command view's id. */
	readonly view: string;
	/** The accessory option the person chose in this view; null until they do (the view's default). */
	readonly accessory: string | null;
	/** What a form view acts on (`<extension>/<command>`), carried by the push that opened it; absent for a list view. */
	readonly param?: string;
}

export interface CommandStack {
	readonly entries: readonly StackEntry[];
	readonly query: string;
	/**
	 * How many entries `Esc` leaves alone: a command centre opened straight into a view (`/`, a link) has no root the person
	 * came from, so `Esc` closes it from that view. A view pushed from the root is popped.
	 */
	readonly floor: number;
}

export const emptyStack: CommandStack = { entries: [], query: "", floor: 0 };

/** Opens with `view` as the only entry (`Esc` closes from it), or at the root without one. The text starts as given. */
export function openStack(view: string | null, query = ""): CommandStack {
	return {
		entries: view === null ? [] : [{ view, accessory: null }],
		query,
		floor: view === null ? 0 : 1,
	};
}

/** Drills into `view`. `query` replaces the text, which is carried over otherwise; `param` is what a form view acts on. */
export function push(
	stack: CommandStack,
	view: string,
	query?: string,
	param?: string,
): CommandStack {
	return {
		...stack,
		entries: [
			...stack.entries,
			{ view, accessory: null, ...(param === undefined ? {} : { param }) },
		],
		query: query ?? stack.query,
	};
}

/** Back one view; the text stays. At the root nothing is left to pop. */
export function pop(stack: CommandStack): CommandStack {
	return { ...stack, entries: stack.entries.slice(0, -1) };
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

/** `Esc`: pops a view that was pushed, and says when there is nothing left to pop (the command centre closes). */
export function escapeStack(stack: CommandStack): { stack: CommandStack; close: boolean } {
	return stack.entries.length <= stack.floor
		? { stack, close: true }
		: { stack: pop(stack), close: false };
}
