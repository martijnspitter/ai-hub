// Public surface of the cards feature: the cards a message carries (ADR-0026), mapped from their data and drawn by
// the design-system component for their type@version. The chat feature draws them in its timeline.

export { cardsFeature } from "./cards.feature";
export { toCardViewModels } from "./services/card.mapper";
export type { ApprovalHandlers, CardContext, CardViewModel } from "./types/card.types";
export { AskNoteFieldView } from "./views/ask-note-field.view";
export { CardView } from "./views/card.view";
