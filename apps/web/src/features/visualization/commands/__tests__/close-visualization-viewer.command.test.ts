import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { visualizationViewerClosed } from "../../store/visualization.slice";
import {
	CloseVisualizationViewerCommand,
	closeVisualizationViewerHandler,
} from "../close-visualization-viewer.command";

describe("CloseVisualizationViewerCommand handler", () => {
	it("dispatches exactly once", () => {
		const dispatched: UnknownAction[] = [];
		closeVisualizationViewerHandler(CloseVisualizationViewerCommand(), {
			dispatch: (action) => dispatched.push(action),
		});
		expect(dispatched).toEqual([visualizationViewerClosed()]);
	});
});
