import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { ActionServiceToken } from "@/core/services/action.service";
import type { DiffCardViewModel } from "../types/diff-card.types";

/** A `diff@1` card (#443): its button runs `diff.open`, with where it leads (the panel, or the page on a phone). */
export function useDiffCard(card: DiffCardViewModel) {
	const actions = useInjected(ActionServiceToken);
	return {
		viewModel: card,
		handlers: {
			onOpen: () => void actions.runById("diff.open", contextOf({ href: card.openHref })),
		},
	};
}
