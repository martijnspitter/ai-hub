export const REPO_ADDED = "repo.added";
export const REPO_REMOVED = "repo.removed";

/** The event types the repos feature projects; the event stream adapter subscribes to them. */
export const repoEventTypes = [REPO_ADDED, REPO_REMOVED] as const;
