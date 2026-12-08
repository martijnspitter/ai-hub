import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { visualizationViewerOpened } from "../../store/visualization.slice";
import {
	OpenVisualizationViewerCommand,
	openVisualizationViewerHandler,
} from "../open-visualization-viewer.command";

describe("OpenVisualizationViewerCommand handler", () => {
	it("dispatches exactly once", () => {
		const dispatched: UnknownAction[] = [];
		openVisualizationViewerHandler(
			OpenVisualizationViewerCommand({ kind: "mermaid", source: "graph TD; A-->B" }),
			{ dispatch: (action) => dispatched.push(action) },
		);
		expect(dispatched).toEqual([
			visualizationViewerOpened({ kind: "mermaid", source: "graph TD; A-->B" }),
		]);
	});
});
