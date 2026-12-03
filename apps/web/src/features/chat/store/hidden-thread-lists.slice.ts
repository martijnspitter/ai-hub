import { createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { viewScopeEnded } from "@/core/store/view-scope";

type HiddenThreadListsState = Readonly<Record<string, true>>;

const initialState: HiddenThreadListsState = {};

// The chat views (by view scope) whose thread list the person hid with `[` while a thread is open (#159); it shows
// again when the view unmounts, e.g. when the thread is closed.
const hiddenThreadListsSlice = createSlice({
	name: "hiddenThreadLists",
	initialState,
	reducers: {
		threadListToggled(state, action: PayloadAction<string>) {
			if (state[action.payload]) {
				delete state[action.payload];
			} else {
				state[action.payload] = true;
			}
		},
	},
	extraReducers: (builder) => {
		builder.addCase(viewScopeEnded, (state, action) => {
			delete state[action.payload];
		});
	},
});

export const { threadListToggled } = hiddenThreadListsSlice.actions;
export const hiddenThreadListsReducer = hiddenThreadListsSlice.reducer;

export interface HiddenThreadListsRootState {
	readonly hiddenThreadLists: HiddenThreadListsState;
}

export const selectThreadListHidden = (state: HiddenThreadListsRootState, scope: string) =>
	state.hiddenThreadLists[scope] === true;
