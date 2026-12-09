export const RUNNER_REPO_PLACEMENT_SET = "runner.repo_placement_set";
export const RUNNER_REPO_PLACEMENT_CHECKED = "runner.repo_placement_checked";

/** The event types this feature projects; the event stream adapter subscribes to them. */
export const placementEventTypes = [
	RUNNER_REPO_PLACEMENT_SET,
	RUNNER_REPO_PLACEMENT_CHECKED,
] as const;
