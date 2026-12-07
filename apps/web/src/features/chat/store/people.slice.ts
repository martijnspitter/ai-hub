import { createSlice } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "@/core/store/events";
import { nameChangeOf } from "@/core/store/name-changes";
import { signedOut } from "@/core/store/session";
import type { Person } from "../types/chat.types";
import { USER_JOINED, type UserJoinedPayload } from "./chat-events";
import { peopleLoaded } from "./snapshots";

interface PeopleState {
	readonly items: readonly Person[];
}

const initialState: PeopleState = { items: [] };

// Everyone in the org, for @ autocomplete: seeded by `list_users`, kept live by `user.joined`, so people who join
// while the app is open can be mentioned without a reload. A snapshot can be older than a `user.joined` that overtook
// it, so it adds to the people already known instead of replacing them.
const peopleSlice = createSlice({
	name: "people",
	initialState,
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(peopleLoaded, (state, action) => {
				const loaded = new Set(action.payload.map((person) => person.id));
				state.items = [
					...action.payload,
					...state.items.filter((person) => !loaded.has(person.id)),
				];
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					const rename = nameChangeOf(event);
					if (rename?.kind === "user") {
						state.items = state.items.map((person) =>
							person.id === rename.userId ? { ...person, displayName: rename.displayName } : person,
						);
						continue;
					}
					if (!isEventOfType<UserJoinedPayload>(event, USER_JOINED)) {
						continue;
					}
					const { user_id, handle, display_name } = event.payload;
					if (!state.items.some((person) => person.id === user_id)) {
						state.items = [...state.items, { id: user_id, handle, displayName: display_name }];
					}
				}
			})
			.addCase(signedOut, () => initialState);
	},
});

export const peopleReducer = peopleSlice.reducer;

export interface PeopleRootState {
	readonly people: ReturnType<typeof peopleReducer>;
}

export const selectPeople = (state: PeopleRootState) => state.people.items;
