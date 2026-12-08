import { createAction, createSlice, type PayloadAction } from "@reduxjs/toolkit";
import { signedOut } from "@/core/store/session";
import type { VisualizationKind } from "@/shared/lib/visualizations";

/** A diagram or chart was opened in the full-screen viewer. */
export const visualizationViewerOpened = createAction<{
	readonly kind: VisualizationKind;
	readonly source: string;
}>("visualization/viewerOpened");

/** The viewer was closed. */
export const visualizationViewerClosed = createAction("visualization/viewerClosed");

interface VisualizationState {
	/** What the viewer shows, or showed last: it fades out still showing it. */
	readonly shown: { readonly kind: VisualizationKind; readonly source: string } | null;
	readonly open: boolean;
}

const initialState: VisualizationState = { shown: null, open: false };

const visualizationSlice = createSlice({
	name: "visualization",
	initialState,
	reducers: {},
	extraReducers: (builder) => {
		builder
			.addCase(
				visualizationViewerOpened,
				(
					state,
					action: PayloadAction<{ readonly kind: VisualizationKind; readonly source: string }>,
				) => {
					state.shown = action.payload;
					state.open = true;
				},
			)
			.addCase(visualizationViewerClosed, (state) => {
				state.open = false;
			})
			.addCase(signedOut, () => initialState);
	},
});

export const visualizationReducer = visualizationSlice.reducer;

export interface VisualizationRootState {
	readonly visualization: VisualizationState;
}

export const selectVisualizationViewer = (state: VisualizationRootState) => state.visualization;
