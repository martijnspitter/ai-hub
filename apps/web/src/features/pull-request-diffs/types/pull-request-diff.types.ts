// The "View diff" of a pull request's or commit's tag (#445, #850): where it is offered and what its button shows.

/** The thread a pull request's tags are in: what "View diff" asks the hub about and where it opens. */
export interface PullRequestDiffThread {
	readonly threadId: string;
	/** The thread's own path, where the panel opens; empty when unknown (the diff opens on its own page then). */
	readonly threadPath: string;
}

/** What the button of one tag shows. */
export interface PullRequestDiffActionViewModel {
	/** "View diff": its tooltip and accessible name. */
	readonly label: string;
	/** The hub is reading the pull request (the first open can take a few seconds). */
	readonly pending: boolean;
}

export interface PullRequestDiffActionHandlers {
	readonly onView: () => void;
}
