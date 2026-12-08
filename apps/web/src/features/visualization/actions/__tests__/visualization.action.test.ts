import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { CloseVisualizationViewerCommand } from "../../commands/close-visualization-viewer.command";
import { DownloadVisualizationCommand } from "../../commands/download-visualization.command";
import { OpenVisualizationViewerCommand } from "../../commands/open-visualization-viewer.command";
import { visualizationActions } from "../visualization.action";

const byId = (id: string) => visualizationActions.find((action) => action.id === id);

describe("visualization actions", () => {
	it("visualization.expand opens the block in the context, on shift+f", () => {
		const expand = byId("visualization.expand");
		expect(expand?.where).toBe("visualization");
		expect(expand?.keybinding).toBe("shift+f");
		expect(expand?.command(contextOf({ kind: "vega-lite", source: "{}" }))).toEqual(
			OpenVisualizationViewerCommand({ kind: "vega-lite", source: "{}" }),
		);
	});

	it("visualization.expand creates nothing for an unknown kind or without a source", () => {
		const expand = byId("visualization.expand");
		expect(expand?.command(contextOf({ kind: "plantuml", source: "x" }))).toBeNull();
		expect(expand?.command(contextOf({ kind: "mermaid" }))).toBeNull();
		expect(expand?.command(emptyActionContext)).toBeNull();
	});

	it("visualization.close creates the close command", () => {
		expect(byId("visualization.close")?.command(emptyActionContext)).toEqual(
			CloseVisualizationViewerCommand(),
		);
	});

	it("visualization.download carries the file to the command", () => {
		const data = {
			format: "png",
			name: "mermaid",
			svg: "<svg/>",
			width: "300",
			height: "200",
			background: "white",
		};
		expect(byId("visualization.download")?.command(contextOf(data))).toEqual(
			DownloadVisualizationCommand(data as never),
		);
		expect(
			byId("visualization.download")?.command(contextOf({ ...data, format: "gif" })),
		).toBeNull();
	});
});
