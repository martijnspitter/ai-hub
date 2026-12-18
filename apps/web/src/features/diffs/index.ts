// Public surface of the diffs feature (#443, ADR-0036): the panel beside a thread and the page the router mounts, what the
// `diff@1` card and the stand-in build on (the model, `toStatus`, `signed`, the adapter port), and the pure body the
// workshop's specimens draw.

export { diffsAvailable } from "./adapters/availability.adapter";
export { DiffsAdapterToken, type IDiffsAdapter } from "./adapters/diffs.adapter";
export { diffsFeature } from "./diffs.feature";
export { signed, toStatus } from "./services/diff-files.mapper";
export { toDiffViewModel } from "./services/diff-view.mapper";
export type {
	DiffCollapseReason,
	DiffDocument,
	DiffFile,
	DiffFileStatus,
	DiffRecord,
	DiffSourceKind,
	DiffViewHandlers,
	DiffViewModel,
} from "./types/diff.types";
export { DiffBodyView } from "./views/diff-body.view";
export { DiffPageView } from "./views/diff-page.view";
export { DiffPanelView } from "./views/diff-panel.view";
