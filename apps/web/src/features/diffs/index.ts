// Public surface of the diffs feature (#443, ADR-0036): the panel beside a thread and the page the router mounts, what the
// `diff@1` card builds on (the model, `toStatus`, `signed`), and the pure body and mappers the workshop's specimens draw.

export { diffsFeature } from "./diffs.feature";
export { signed, toStatus } from "./services/diff-files.mapper";
export { toDiffViewModel } from "./services/diff-view.mapper";
export type {
	DiffRecord,
	DiffViewHandlers,
	DiffViewModel,
} from "./types/diff.types";
export { DiffBodyView } from "./views/diff-body.view";
export { DiffPageView } from "./views/diff-page.view";
export { DiffPanelView } from "./views/diff-panel.view";
