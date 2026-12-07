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

interface CommandCentreState {
	readonly panel: CommandCentrePanel | null;
	readonly query: string;
	/** The views pushed on the command centre, oldest first; none at the root. Lives only while it is open. */
	readonly stack: readonly StackEntry[];
	/** How many of them `Esc` leaves alone (1 when opened straight into a view). */
	readonly floor: number;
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
	highlighted: null,
	actionsOpen: false,
	recents: [],
};

const commandCentreSlice = createSlice({
	name: "commandCentre",
	initialState,
	reducers: {
		commandCentreChanged(state, action: PayloadAction<CommandCentreChange>) {
			const change = action.payload;
			let stack: CommandStack = { entries: state.stack, query: state.query, floor: state.floor };
			if (change.panel !== undefined) {
				state.panel = change.panel;
				// Every opening starts with an empty search at the root (or in the view asked for), and so does closing.
				stack = openStack(change.panel !== null ? (change.view ?? null) : null);
			}
			if (change.push) {
				stack = push(stack, change.push.view, change.push.query);
			}
			if (change.pop) {
				stack = pop(stack);
			}
			if (change.escape) {
				const next = escapeStack(stack);
				stack = next.close ? openStack(null) : next.stack;
				if (next.close) {
					state.panel = null;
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
				state.highlighted = null;
				state.actionsOpen = false;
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
