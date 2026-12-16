import type { DesignCardEntry } from "../types/design.types";

/** A `design@1` card (#786): one tile per variant, each its own view (it reads its artifact). */
export function useDesignCard(entries: readonly DesignCardEntry[]) {
	return {
		viewModel: {
			/** The ids of the card's designs: each tile opens with them as its siblings. */
			siblings: entries.map((entry) => entry.id),
		},
		handlers: {},
	};
}
