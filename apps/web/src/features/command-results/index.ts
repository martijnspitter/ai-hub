// Public surface of the command-results feature (#752): a command's answer as one card, a frame plus sections
// (ADR-0038 amendment 2): its data checked and mapped, its views, and the workshop's specimens. Where a run is in a thread
// (live, with its actions) is `command-runs`.

export { commandResultsFeature } from "./command-results.feature";
export { resultRunOf, toPendingResult, toResultCard } from "./services/result-card.mapper";
export { parseResultCard } from "./services/result-data.mapper";
export type {
	CommandResultViewModel,
	ResultCardViewModel,
	ResultRun,
} from "./types/command-result.types";
export { CommandResultSpecimensView } from "./views/command-result-specimens.view";
export { ResultFrameView } from "./views/result-frame.view";
export { ResultLayoutView, WaitingSectionsView } from "./views/result-layouts.view";
