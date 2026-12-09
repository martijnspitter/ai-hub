import { createSlice } from "@reduxjs/toolkit";
import { eventsReceived, isEventOfType } from "./events";
import { bootstrapReceived, signedOut } from "./session";

/**
 * The kinds of connection the org has (ADR-0037): `github`, `linear`. A client shows nothing of a service the org has not
 * connected (decision 15). The projection: seeded by `connected_services` in the bootstrap, then `connection.created` adds
 * its `kind` and `connection.revoked` removes it. A repeated event changes nothing.
 */
interface ServicesState {
	readonly connected: readonly string[];
}

const initialState: ServicesState = { connected: [] };

const servicesSlice = createSlice({
	name: "services",
	initialState,
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(bootstrapReceived, (state, action) => {
				state.connected = [...action.payload.connected_services];
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (isEventOfType(event, "connection.created")) {
						if (!state.connected.includes(event.payload.kind)) {
							state.connected.push(event.payload.kind);
						}
					} else if (isEventOfType(event, "connection.revoked")) {
						state.connected = state.connected.filter((kind) => kind !== event.payload.kind);
					}
				}
			})
			.addCase(signedOut, () => initialState);
	},
});

export const servicesReducer = servicesSlice.reducer;

export interface ServicesRootState {
	readonly services: ServicesState;
}

/** Whether the org has an active connection of `kind`. */
export const selectServiceConnected = (kind: string) => (state: ServicesRootState) =>
	state.services.connected.includes(kind);
