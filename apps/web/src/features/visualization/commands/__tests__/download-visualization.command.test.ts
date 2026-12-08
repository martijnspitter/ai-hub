import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import {
	createDownloadVisualizationHandler,
	DownloadVisualizationCommand,
} from "../download-visualization.command";

describe("DownloadVisualizationCommand handler", () => {
	it("hands the file to the adapter and dispatches nothing", async () => {
		const saved: unknown[] = [];
		const dispatched: UnknownAction[] = [];
		const file = {
			format: "svg",
			name: "chart",
			svg: "<svg/>",
			width: "1",
			height: "1",
			background: "white",
		} as const;
		const ok = await createDownloadVisualizationHandler({
			save: async (f) => {
				saved.push(f);
				return true;
			},
		})(DownloadVisualizationCommand(file), { dispatch: (action) => dispatched.push(action) });
		expect(ok).toBe(true);
		expect(saved).toEqual([file]);
		expect(dispatched).toEqual([]);
	});
});
