// Public surface of the references feature (#636): the pull requests and issues a thread references, with the state the
// hub knows (ADR-0037). The thread overview lists them; their links in messages show it too, each as one reference tag
// (#729).

export { toOverviewReference } from "./adapters/reference.adapter";
export { referencesFeature } from "./references.feature";
export { withLinkedItemChange, withoutLinkedIssue } from "./services/linked-item.mapper";
export { referenceRow, referenceTag, toReferenceStates } from "./services/reference.mapper";
export type { OverviewReference, ReferenceRowViewModel } from "./types/reference.types";
export { LinkIssueButtonView } from "./views/link-issue-button.view";
export { ReferencesBodyView } from "./views/references-body.view";
