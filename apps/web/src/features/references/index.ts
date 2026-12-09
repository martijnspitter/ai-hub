// Public surface of the references feature (#636): the pull requests and issues a thread references, with the state the
// hub knows (ADR-0037). The thread overview lists them; the state also shows as a pill beside their links in messages.

export { toOverviewReference } from "./adapters/reference.adapter";
export { referencesFeature } from "./references.feature";
export { withLinkedItemChange } from "./services/linked-item.mapper";
export { referenceRow, toReferenceStates } from "./services/reference.mapper";
export type { OverviewReference, ReferenceRowViewModel } from "./types/reference.types";
export { ReferencesBodyView } from "./views/references-body.view";
