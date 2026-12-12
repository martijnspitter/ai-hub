import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import {
	back,
	type CommandStack,
	escapeStack,
	openStack,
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
	/** The views on top of the root, oldest first; none at the root. Kept on a close to resume (#648). */
	readonly stack: readonly StackEntry[];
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
	// A view dropped from the top takes its text with it: the view under it gets back the text it had.
	const firstDropped = state.stack[entries.length];
	const dropped = firstDropped !== undefined;
	const remembered: CommandStack = { entries, query: firstDropped?.below ?? state.query };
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
			let stack: CommandStack = { entries: state.stack, query: state.query };
			let resumedHighlight = false;
			if (change.panel !== undefined) {
				const wasOpen = state.panel === "search";
				if (change.panel === "search") {
					const opened = openOrResume(state, change);
					stack = opened.stack;
					resumedHighlight = opened.keepHighlight;
					state.closedAt = null;
				} else if (wasOpen) {
					// Closing keeps the stack (views, accessory, query, highlight); an item that ran resets it.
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
			if (change.back) {
				stack = back(stack);
			}
			if (change.escape) {
				const next = escapeStack(stack);
				if (next.close) {
					// `Esc` closes only at the root (#687), which starts empty next time.
					stack = openStack(null);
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
				change.back === true ||
				change.escape === true ||
				change.accessory !== undefined
			) {
				state.stack = [...stack.entries];
			}
			state.query = stack.query;
			// What was highlighted or listed belongs to the list that was on screen.
			const moved =
				change.panel !== undefined ||
				change.push !== undefined ||
				change.back === true ||
				change.escape === true;
			if (moved) {
				state.actionsOpen = false;
				// Closing keeps the highlight (unless an item ran), and so does a resumed opening.
				const closedKeeping = change.panel === null && change.reset !== true;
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
