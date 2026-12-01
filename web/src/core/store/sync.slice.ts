import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived } from "./events";

/** The state of the live event stream connection. */
export type ConnectionStatus = "idle" | "connecting" | "open" | "reconnecting" | "closed";

export interface SyncState {
	/** The highest event seq applied to the store; the stream resumes after it. */
	readonly cursor: number | null;
	readonly connection: ConnectionStatus;
}

const initialState: SyncState = { cursor: null, connection: "idle" };

const syncSlice = createSlice({
	name: "sync",
	initialState,
	reducers: {
		connectionChanged(state, action: PayloadAction<ConnectionStatus>) {
			state.connection = action.payload;
		},
	},
	extraReducers: (builder) => {
		builder.addCase(eventsReceived, (state, action) => {
			for (const event of action.payload) {
				if (state.cursor === null || event.seq > state.cursor) {
					state.cursor = event.seq;
				}
			}
		});
	},
});

export const { connectionChanged } = syncSlice.actions;
export const syncReducer = syncSlice.reducer;

export interface SyncRootState {
	readonly sync: SyncState;
}

export const selectConnection = (state: SyncRootState) => state.sync.connection;
export const selectCursor = (state: SyncRootState) => state.sync.cursor;
