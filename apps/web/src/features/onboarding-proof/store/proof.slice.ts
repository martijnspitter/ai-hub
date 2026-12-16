import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { eventsReceived } from "@/core/store/events";
import { bootstrapReceived, signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { OnboardingProof, ProofMe } from "../types/proof.types";
import { proofEventTypes } from "./proof-events";

interface OnboardingProofState {
	/** The proof as the hub last said it, or null before the first read. */
	readonly proof: OnboardingProof | null;
	/** What was typed in the test message's field, by the view scope of the page. */
	readonly drafts: Readonly<Record<string, string>>;
	/** You and your agent, from the bootstrap: who the test message is from and to. Null before it. */
	readonly me: ProofMe | null;
	/** Counts the events that can change the proof: when it moves, the page reads it again. */
	readonly changes: number;
}

const initialState: OnboardingProofState = { proof: null, drafts: {}, me: null, changes: 0 };

const eventTypes: ReadonlySet<string> = new Set(proofEventTypes);

// The proof is derived by the hub (the runner's presence and checks, the message's events): the client doesn't predict
// it, a read seeds it, and an event that can change it only says "read it again". The draft is local state: a
// `change_test_message` command. `me` seeds from the bootstrap, as the chat's does.
const onboardingProofSlice = createSlice({
	name: "onboardingProof",
	initialState,
	reducers: {
		onboardingProofLoaded(state, action: PayloadAction<OnboardingProof>) {
			state.proof = action.payload;
		},
		testMessageChanged(state, action: PayloadAction<{ scope: string; body: string }>) {
			state.drafts[action.payload.scope] = action.payload.body;
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(signedOut, () => initialState)
			.addCase(viewScopeEnded, (state, action) => {
				delete state.drafts[action.payload];
			})
			.addCase(bootstrapReceived, (state, action) => {
				const { acting_as, agent } = action.payload.me;
				state.me = { actor: acting_as, agentHandle: agent.handle };
			})
			.addCase(eventsReceived, (state, action) => {
				if (action.payload.some((event) => eventTypes.has(event.type))) {
					state.changes += 1;
				}
			});
	},
});

export const { onboardingProofLoaded, testMessageChanged } = onboardingProofSlice.actions;
export const onboardingProofReducer = onboardingProofSlice.reducer;

export interface OnboardingProofRootState {
	readonly onboardingProof: OnboardingProofState;
}

export const selectOnboardingProof = (state: OnboardingProofRootState) =>
	state.onboardingProof.proof;
/** What was typed in the scope's test message field, or null: the field shows the hub's suggestion. */
export const selectTestMessageDraft = (state: OnboardingProofRootState, scope: string) =>
	state.onboardingProof.drafts[scope] ?? null;
export const selectProofMe = (state: OnboardingProofRootState) => state.onboardingProof.me;
export const selectProofChanges = (state: OnboardingProofRootState) =>
	state.onboardingProof.changes;
