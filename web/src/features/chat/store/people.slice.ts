import { createSlice } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";
import type { Person } from "../types/chat.types";
import { peopleLoaded } from "./snapshots";

interface PeopleState {
	readonly items: readonly Person[];
}

const initialState: PeopleState = { items: [] };

// Everyone in the org, for @ autocomplete: a `list_users` snapshot (people aren't event-sourced on the client yet).
const peopleSlice = createSlice({
	name: "people",
	initialState,
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(peopleLoaded, (state, action) => {
				state.items = [...action.payload];
			})
			.addCase(signedOut, () => initialState);
	},
});

export const peopleReducer = peopleSlice.reducer;

export interface PeopleRootState {
	readonly people: ReturnType<typeof peopleReducer>;
}

export const selectPeople = (state: PeopleRootState) => state.people.items;
