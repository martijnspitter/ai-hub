import { useDesignsAvailableRepository } from "../repositories/use-designs-available.repository";
import type { DesignCardEntry } from "../types/design.types";

/**
 * A `design@1` card (#786): one tile per variant, each its own view (it reads its artifact). Offered only where the web
 * offers designs; elsewhere nothing is drawn and the message's text stands for the card.
 */
export function useDesignCard(entries: readonly DesignCardEntry[]) {
	return {
		viewModel: {
			available: useDesignsAvailableRepository(),
			/** The ids of the card's designs: each tile opens with them as its siblings. */
			siblings: entries.map((entry) => entry.id),
		},
		handlers: {},
	};
}
