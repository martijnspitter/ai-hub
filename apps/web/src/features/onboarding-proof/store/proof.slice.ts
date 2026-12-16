import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { OnboardingProof } from "../types/proof.types";

interface OnboardingProofState {
	/** The proof as the hub last said it, or null before the first read. */
	readonly proof: OnboardingProof | null;
	/** What the person typed in the test message's field, by the view scope of the page. */
	readonly drafts: Readonly<Record<string, string>>;
}

const initialState: OnboardingProofState = { proof: null, drafts: {} };

// The proof is derived by the hub (the runner's presence and checks, the message's events): the client doesn't predict
// it, a read seeds it. The draft is local state: a `change_test_message` command.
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
