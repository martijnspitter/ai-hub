import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { ProfileForm } from "../types/session.types";

export interface ProfileFormChange {
	readonly scope: string;
	readonly change: ProfileForm;
}

type ProfileFormState = Readonly<Record<string, ProfileForm>>;

const initialState: ProfileFormState = {};

// What is typed into a profile form, by the form's view scope; it goes when the form unmounts.
const profileFormSlice = createSlice({
	name: "profileForm",
	initialState,
	reducers: {
		profileFormChanged(state, action: PayloadAction<ProfileFormChange>) {
			const { scope, change } = action.payload;
			state[scope] = { ...state[scope], ...change };
		},
	},
	extraReducers: (builder) => {
		builder.addCase(viewScopeEnded, (state, action) => {
			delete state[action.payload];
		});
	},
});

export const { profileFormChanged } = profileFormSlice.actions;
export const profileFormReducer = profileFormSlice.reducer;

export interface ProfileFormRootState {
	readonly profileForm: ProfileFormState;
}

export const selectProfileForm = (state: ProfileFormRootState, scope: string): ProfileForm | null =>
	state.profileForm[scope] ?? null;
