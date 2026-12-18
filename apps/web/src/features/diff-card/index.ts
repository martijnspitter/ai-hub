// Public surface of the diff-card feature (#443): the cards feature parses a `diff@1` card's data with `toDiffCardData`,
// builds its view model with `toDiffCardViewModel` and draws it with `DiffCardView`; the workshop draws `DiffCardBodyView`.

export { diffCardFeature } from "./diff-card.feature";
export { toDiffCardData, toDiffCardViewModel, toDiffOpenHref } from "./services/diff-card.mapper";
export type { DiffCardViewModel } from "./types/diff-card.types";
export { DiffCardBodyView, DiffCardView } from "./views/diff-card.view";
