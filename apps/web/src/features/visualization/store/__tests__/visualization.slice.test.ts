import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import {
	visualizationReducer,
	visualizationViewerClosed,
	visualizationViewerOpened,
} from "../visualization.slice";

const diagram = { kind: "mermaid", source: "graph TD; A-->B" } as const;

describe("visualization slice", () => {
	it("opens the viewer on a diagram", () => {
		const state = visualizationReducer(undefined, visualizationViewerOpened(diagram));
		expect(state).toEqual({ shown: diagram, open: true });
	});

	it("closing keeps what was shown, so the viewer can fade out showing it", () => {
		const open = visualizationReducer(undefined, visualizationViewerOpened(diagram));
		expect(visualizationReducer(open, visualizationViewerClosed())).toEqual({
			shown: diagram,
			open: false,
		});
	});

	it("forgets it when signing out", () => {
		const open = visualizationReducer(undefined, visualizationViewerOpened(diagram));
		expect(visualizationReducer(open, signedOut())).toEqual({ shown: null, open: false });
	});
});
