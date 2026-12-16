import { describe, expect, it } from "vitest";
import { designSpecimens } from "../design-samples.mapper";

describe("designSpecimens", () => {
	const specimens = designSpecimens();

	it("draws the card with its three variants, each with a preview URL", () => {
		expect(specimens.card.map((tile) => tile.name)).toEqual([
			"A · Roomy",
			"B · Compact",
			"C · Tabs",
		]);
		for (const tile of specimens.card) {
			expect(tile.src).toMatch(/^data:text\/html/);
		}
	});

	it("shows a withdrawn, loading or failed tile without a frame", () => {
		for (const state of specimens.states) {
			expect(state.tile.src).toBeNull();
		}
	});

	it("compares two versions side by side, and shows nothing for a withdrawn design", () => {
		const compare = specimens.viewers.find((viewer) => viewer.key === "compare");
		expect(compare?.viewModel.frames.map((frame) => frame.caption)).toEqual([
			"Version 1",
			"Version 2",
		]);
		const withdrawn = specimens.viewers.find((viewer) => viewer.key === "withdrawn");
		expect(withdrawn?.viewModel.state).toBe("withdrawn");
		expect(withdrawn?.viewModel.frames).toEqual([]);
	});
});
