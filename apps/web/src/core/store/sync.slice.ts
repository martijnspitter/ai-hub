import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived } from "./events";
import { bootstrapReceived, signedOut } from "./session";

/** The state of the live event stream connection. */
export type ConnectionStatus = "idle" | "connecting" | "open" | "reconnecting" | "closed";

export interface SyncState {
	/** The highest event seq applied to the store; the stream resumes after it. */
	readonly cursor: number | null;
	readonly connection: ConnectionStatus;
	/** How many times the stream came back after a drop (the hub restarted, the network blinked). */
	readonly reconnects: number;
}

const initialState: SyncState = { cursor: null, connection: "idle", reconnects: 0 };

const syncSlice = createSlice({
	name: "sync",
	initialState,
	reducers: {
		connectionChanged(state, action: PayloadAction<ConnectionStatus>) {
			state.connection = action.payload;
		},
		/** The stream is open again after `reconnecting`: what the hub says about itself may have changed. */
		streamReconnected(state) {
			state.reconnects += 1;
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(bootstrapReceived, (state, action) => {
				if (state.cursor === null || action.payload.seq > state.cursor) {
					state.cursor = action.payload.seq;
				}
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					if (state.cursor === null || event.seq > state.cursor) {
						state.cursor = event.seq;
					}
				}
			})
			.addCase(signedOut, (state) => {
				state.cursor = null;
			});
	},
});

export const { connectionChanged, streamReconnected } = syncSlice.actions;
export const syncReducer = syncSlice.reducer;

export interface SyncRootState {
	readonly sync: SyncState;
}

export const selectConnection = (state: SyncRootState) => state.sync.connection;
export const selectReconnects = (state: SyncRootState) => state.sync.reconnects;
export const selectCursor = (state: SyncRootState) => state.sync.cursor;
