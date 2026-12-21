import { createSlice } from "@reduxjs/toolkit";
import { eventsReceived } from "@/core/store/events";
import { nameChangeOf } from "@/core/store/name-changes";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import { renamedActor } from "@/shared/lib/actor-names";
import type { ComposerMe } from "../types/composer.types";

interface ComposerMeState {
	readonly me: ComposerMe | null;
}

const initialState: ComposerMeState = { me: null };

// Who the composer writes as: seeds from the bootstrap, as the chat's `me` does, and follows a rename (#402).
const composerMeSlice = createSlice({
	name: "composerMe",
	initialState,
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(bootstrapReceived, (state, action) => {
				const { acting_as, agent } = action.payload.me;
				state.me = { actor: acting_as, agentHandle: agent.handle };
			})
			.addCase(eventsReceived, (state, action) => {
				for (const event of action.payload) {
					const rename = nameChangeOf(event);
					if (rename && state.me) {
						state.me = { ...state.me, actor: renamedActor(state.me.actor, rename) };
					}
				}
			})
			.addCase(signedOut, () => initialState);
	},
});

export const composerMeReducer = composerMeSlice.reducer;

export interface ComposerMeRootState {
	readonly composerMe: ReturnType<typeof composerMeReducer>;
}

export const selectComposerMe = (state: ComposerMeRootState) => state.composerMe.me;
