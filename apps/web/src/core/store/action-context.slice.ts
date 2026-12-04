import { createSelector, createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { type ActionContext, emptyActionContext } from "../actions/action";
import { viewScopeEnded } from "./view-scope";

export interface ActionContextPublication {
	readonly scope: string;
	readonly contexts: readonly string[];
	readonly data: Readonly<Record<string, string>>;
}

type ActionContextState = Readonly<Record<string, Omit<ActionContextPublication, "scope">>>;

const initialState: ActionContextState = {};

// What the views on screen tell the action system (the open thread, the selected ask), by view scope: a view
// publishes again when it changes, and it ends with the view, like any state kept for one view.
const actionContextSlice = createSlice({
	name: "actionContext",
	initialState,
	reducers: {
		actionContextPublished(state, action: PayloadAction<ActionContextPublication>) {
			const { scope, ...entry } = action.payload;
			return { ...state, [scope]: entry };
		},
	},
	extraReducers: (builder) => {
		builder.addCase(viewScopeEnded, (state, action) => {
			if (!(action.payload in state)) {
				return state;
			}
			const { [action.payload]: _ended, ...rest } = state;
			return rest;
		});
	},
});

export const { actionContextPublished } = actionContextSlice.actions;
export const actionContextReducer = actionContextSlice.reducer;

export interface ActionContextRootState {
	readonly actionContext: ActionContextState;
}

/** The contexts and values of every view on screen, together (a later publication wins on a shared key). */
export const selectActionContext = createSelector(
	[(state: ActionContextRootState) => state.actionContext],
	(entries): ActionContext => {
		const published = Object.values(entries);
		if (published.length === 0) {
			return emptyActionContext;
		}
		return {
			contexts: [...new Set(published.flatMap((entry) => entry.contexts))],
			data: Object.assign({}, ...published.map((entry) => entry.data)),
		};
	},
);
