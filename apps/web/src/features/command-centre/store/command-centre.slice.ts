import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import {
	type CommandStack,
	escapeStack,
	openStack,
	pop,
	push,
	type StackEntry,
	setAccessory,
	setQuery,
} from "@/core/actions/command-stack";
import { signedOut } from "@/core/store/session";
import type { CommandCentreChange, CommandCentrePanel } from "../types/command-centre.types";

export const maxRecents = 5;

/** How long a closed command centre remembers where it was (Raycast's default). */
export const resumeWindowMs = 90_000;

interface CommandCentreState {
	readonly panel: CommandCentrePanel | null;
	readonly query: string;
	/** The views pushed on the command centre, oldest first; none at the root. Lives only while it is open. */
	readonly stack: readonly StackEntry[];
	/** How many of them `Esc` leaves alone (1 when opened straight into a view). */
	readonly floor: number;
	/** When the command centre last closed (the change's `at`); null while open or never opened. */
	readonly closedAt: number | null;
	/** The item the list highlights in a view. */
	readonly highlighted: string | null;
	/** The action panel (`⌘K`) of the highlighted item is open. */
	readonly actionsOpen: boolean;
	/** Item ids (`action:<id>`, `place:<path>`) the person ran lately, latest first. */
	readonly recents: readonly string[];
}

const initialState: CommandCentreState = {
	panel: null,
	query: "",
	stack: [],
	floor: 0,
	closedAt: null,
	highlighted: null,
	actionsOpen: false,
	recents: [],
};

/**
 * What opening the command centre shows (#648): the remembered stack (views the person left on top that read what was on
 * screen dropped, and everything forgotten after `resumeWindowMs` closed), or the view asked for, resumed when it is on
 * top of what was remembered. A text asked for replaces the remembered one.
 */
function openOrResume(
	state: CommandCentreState,
	change: CommandCentreChange,
): { stack: CommandStack; keepHighlight: boolean } {
	const stale =
		state.closedAt !== null &&
		change.at !== undefined &&
		change.at - state.closedAt > resumeWindowMs;
	if (stale) {
		return { stack: openStack(change.view ?? null, change.query ?? ""), keepHighlight: false };
	}
	const resumable = new Set(change.resumable ?? []);
	let entries = state.stack;
	while (entries.length > 0 && !resumable.has(entries[entries.length - 1]?.view ?? "")) {
		entries = entries.slice(0, -1);
	}
	const dropped = entries.length !== state.stack.length;
	const remembered: CommandStack = {
		entries,
		query: state.query,
		floor: Math.min(state.floor, entries.length),
	};
	const wanted = change.view;
	if (wanted !== undefined && entries.at(-1)?.view !== wanted) {
		return { stack: openStack(wanted, change.query ?? ""), keepHighlight: false };
	}
	const query = change.query ?? remembered.query;
	return {
		stack: { ...remembered, query },
		keepHighlight: !dropped && query === state.query,
	};
}

const commandCentreSlice = createSlice({
	name: "commandCentre",
	initialState,
	reducers: {
		commandCentreChanged(state, action: PayloadAction<CommandCentreChange>) {
			const change = action.payload;
			let stack: CommandStack = { entries: state.stack, query: state.query, floor: state.floor };
			let resumedHighlight = false;
			if (change.panel !== undefined) {
				const wasOpen = state.panel === "search";
				if (change.panel === "search") {
					const opened = openOrResume(state, change);
					stack = opened.stack;
					resumedHighlight = opened.keepHighlight;
					state.closedAt = null;
				} else if (wasOpen) {
					// Closing keeps the stack (views, accessory, query, highlight, floor); an item that ran resets it.
					state.closedAt = change.at ?? null;
					if (change.reset) {
						stack = openStack(null);
					}
				}
				state.panel = change.panel;
			}
			if (change.push) {
				stack = push(stack, change.push.view, change.push.query, change.push.param);
			}
			if (change.pop) {
				stack = pop(stack);
			}
			if (change.escape) {
				const next = escapeStack(stack);
				if (next.close) {
					// `Esc` from the floor view closes and remembers; at the root it is the root.
					stack = next.stack.entries.length === 0 ? openStack(null) : next.stack;
					state.panel = null;
					state.closedAt = change.at ?? null;
				} else {
					stack = next.stack;
				}
			}
			if (change.query !== undefined) {
				stack = setQuery(stack, change.query);
			}
			if (change.accessory !== undefined) {
				stack = setAccessory(stack, change.accessory);
			}
			// Only a change of the stack replaces it: a highlight must not look like news to what reads the slice.
			if (
				change.panel !== undefined ||
				change.push !== undefined ||
				change.pop === true ||
				change.escape === true ||
				change.accessory !== undefined
			) {
				state.stack = [...stack.entries];
				state.floor = stack.floor;
			}
			state.query = stack.query;
			// What was highlighted or listed belongs to the list that was on screen.
			const moved =
				change.panel !== undefined ||
				change.push !== undefined ||
				change.pop === true ||
				change.escape === true;
			if (moved) {
				state.actionsOpen = false;
				// Closing keeps the highlight (unless an item ran or it was the root), and so does a resumed opening.
				const closedKeeping =
					(change.panel === null && change.reset !== true) ||
					(change.escape === true && state.panel === null && stack.entries.length > 0);
				if (!closedKeeping && !resumedHighlight) {
					state.highlighted = null;
				}
			}
			if (change.highlighted !== undefined) {
				state.highlighted = change.highlighted;
			}
			if (change.actions !== undefined) {
				state.actionsOpen = change.actions;
			}
		},
		recentRemembered(state, action: PayloadAction<string>) {
			state.recents = [
				action.payload,
				...state.recents.filter((id) => id !== action.payload),
			].slice(0, maxRecents);
		},
	},
	extraReducers: (builder) => {
		builder.addCase(signedOut, () => initialState);
	},
});

export const { commandCentreChanged, recentRemembered } = commandCentreSlice.actions;
export const commandCentreReducer = commandCentreSlice.reducer;

export interface CommandCentreRootState {
	readonly commandCentre: CommandCentreState;
}

export const selectCommandCentre = (state: CommandCentreRootState) => state.commandCentre;
