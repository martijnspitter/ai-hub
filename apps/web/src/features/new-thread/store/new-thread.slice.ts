import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import {
	emptyDraft,
	type NewThreadDraft,
	type NewThreadDraftChange,
	type NewThreadMe,
} from "../types/new-thread.types";

interface NewThreadState {
	readonly me: NewThreadMe | null;
	/** What is typed into the New thread form, by the channel's name. */
	readonly drafts: Record<string, NewThreadDraft>;
}

const initialState: NewThreadState = { me: null, drafts: {} };

// The form's draft is local state (a `change_new_thread` command); what it starts arrives as events, which the chat and
// extensions features project. `me` seeds from the bootstrap, as the chat's does: whose message the form shows until the
// hub's arrives.
const newThreadSlice = createSlice({
	name: "newThread",
	initialState,
	reducers: {
		newThreadChanged(state, action: PayloadAction<NewThreadDraftChange>) {
			const { channel, change } = action.payload;
			state.drafts[channel] = { ...(state.drafts[channel] ?? emptyDraft), ...change };
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(signedOut, () => initialState)
			.addCase(bootstrapReceived, (state, action) => {
				const { acting_as, agent } = action.payload.me;
				state.me = {
					actor: acting_as,
					agentHandle: agent.handle,
					agentName: agent.display_name,
				};
			});
	},
});

export const { newThreadChanged } = newThreadSlice.actions;
export const newThreadReducer = newThreadSlice.reducer;

export interface NewThreadRootState {
	readonly newThread: NewThreadState;
}

export const selectNewThreadDraft = (state: NewThreadRootState, channel: string): NewThreadDraft =>
	state.newThread.drafts[channel] ?? emptyDraft;
export const selectNewThreadMe = (state: NewThreadRootState) => state.newThread.me;
