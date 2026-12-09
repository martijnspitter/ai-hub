// Public surface of the cards feature: the cards a message carries (ADR-0026), mapped from their data and drawn by
// the design-system component for their type@version. The chat feature draws them in its timeline.

export { cardsFeature } from "./cards.feature";
export { approvalAskIds, toCardViewModels } from "./services/card.mapper";
export type {
	ApprovalHandlers,
	CardContext,
	CardViewModel,
} from "./types/card.types";
export { CardView } from "./views/card.view";
