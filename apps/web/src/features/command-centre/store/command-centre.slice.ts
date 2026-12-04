import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";
import type { CommandCentreChange, CommandCentrePanel } from "../types/command-centre.types";

export const maxRecents = 5;

interface CommandCentreState {
	readonly panel: CommandCentrePanel | null;
	readonly query: string;
	/** Item ids (`action:<id>`, `place:<path>`) the person ran lately, latest first. */
	readonly recents: readonly string[];
}

const initialState: CommandCentreState = { panel: null, query: "", recents: [] };

const commandCentreSlice = createSlice({
	name: "commandCentre",
	initialState,
	reducers: {
		commandCentreChanged(state, action: PayloadAction<CommandCentreChange>) {
			const { panel, query } = action.payload;
			if (panel !== undefined) {
				state.panel = panel;
				// Every opening starts with an empty search, and so does closing.
				state.query = "";
			}
			if (query !== undefined) {
				state.query = query;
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
