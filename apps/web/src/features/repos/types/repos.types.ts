/** The quiet tag of a channel's repo in its header (#604). */
export interface ChannelRepoTagViewModel {
	/** The short form of the repo (`acme/web`), or the muted "No repo · Set repo". */
	readonly label: string;
	/** What the button is called to a screen reader. */
	readonly ariaLabel: string;
	/** What it says on hover. */
	readonly hint: string;
	/** The repo itself, a normalised remote, "" for none. */
	readonly repo: string;
}

/** The line above the editor while a thread starts in another repo (#604). */
export interface ThreadRepoLineViewModel {
	readonly text: string;
	readonly changeLabel: string;
	readonly repo: string;
}
