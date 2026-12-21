import { createAction, createSlice, type PayloadAction } from "@reduxjs/toolkit";
import type { CommandFailure } from "@/core/commands/command";
import { signedOut } from "@/core/store/session";
import {
	type DiffCommentChangePayload,
	type DiffCommentState,
	initialDiffComment,
} from "../types/anchored-comments.types";
import { applyChange } from "./diff-comment-changes";

/** Optimistic: a comment or a question about a diff is on its way to the hub. */
export const diffCommentSending = createAction<{ readonly diffId: string }>("diffComments/sending");

/** The hub answered: it posted it (the box is done) or refused it (the problem, shown in the box). */
export const diffCommentSettled = createAction<{
	readonly diffId: string;
	readonly failure: CommandFailure | null;
}>("diffComments/settled");

type DiffCommentsState = Readonly<Record<string, DiffCommentState>>;
const initialState: DiffCommentsState = {};

const diffCommentsSlice = createSlice({
	name: "diffComments",
	initialState,
	reducers: {
		diffCommentChanged(state, action: PayloadAction<DiffCommentChangePayload>) {
			const { diffId, change } = action.payload;
			return { ...state, [diffId]: applyChange(state[diffId] ?? initialDiffComment, change) };
		},
	},
	extraReducers: (builder) => {
		builder
			.addCase(diffCommentSending, (state, action) => {
				const { diffId } = action.payload;
				return {
					...state,
					[diffId]: { ...(state[diffId] ?? initialDiffComment), status: "sending", failure: null },
				};
			})
			.addCase(diffCommentSettled, (state, action) => {
				const { diffId, failure } = action.payload;
				if (!failure) {
					const { [diffId]: _done, ...rest } = state;
					return rest;
				}
				return {
					...state,
					[diffId]: { ...(state[diffId] ?? initialDiffComment), status: "failed", failure },
				};
			})
			.addCase(signedOut, () => initialState);
	},
});

export const { diffCommentChanged } = diffCommentsSlice.actions;
export const diffCommentsReducer = diffCommentsSlice.reducer;

export interface DiffCommentsRootState {
	readonly diffComments: DiffCommentsState;
}

export const selectDiffComment = (state: DiffCommentsRootState, diffId: string): DiffCommentState =>
	state.diffComments[diffId] ?? initialDiffComment;
