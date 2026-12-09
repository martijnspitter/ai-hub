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
	/** An admin took it off the org's list: the channel keeps it, the tag says "removed". */
	readonly removed: boolean;
}

/** The line above the editor while a thread starts in another repo (#604). */
export interface ThreadRepoLineViewModel {
	readonly text: string;
	readonly changeLabel: string;
	readonly repo: string;
}

/** A repo on the organisation's list (`list_repos`, glossary: Repo, #603, #617). */
export interface OrgRepo {
	readonly id: string;
	/** The normalised remote (`github.com/acme/web-app`). */
	readonly remote: string;
	readonly name: string;
	readonly defaultBranch: string;
	/** The admin who added it (`usr_…`); "" when the hub doesn't say. */
	readonly addedBy: string;
	readonly addedAt: string;
}

/** A repo runners report that the org's list doesn't have (`list_repo_suggestions`), with who reports it. */
export interface RepoSuggestion {
	readonly remote: string;
	readonly reportedBy: { readonly id: string; readonly name: string }[];
}

/** What an admin typed into the Add form. */
export interface RepoDraft {
	readonly remote: string;
	readonly name: string;
	readonly defaultBranch: string;
}

/** The repo an admin is asked to confirm the removal of. */
export interface RepoRemoval {
	readonly id: string;
	readonly remote: string;
	readonly label: string;
}

/** What Add sends: only the remote is required, the hub defaults the name and the branch. */
export interface AddRepoInput {
	readonly remote: string;
	readonly name?: string;
	readonly defaultBranch?: string;
}

/** A row of the org's list in Settings → Hub → Repos. */
export interface RepoRowViewModel {
	readonly id: string;
	readonly name: string;
	/** The short form (`acme/web-app`); the whole remote on two hosts that share it. */
	readonly label: string;
	/** The whole remote, shown as a hint. */
	readonly remote: string;
	readonly defaultBranch: string;
	/** "Added by Anna · Dec 1, 2026". */
	readonly added: string;
	readonly addedAt: string;
	readonly removeLabel: string;
	/** The context data of `repos.askRemove`. */
	readonly removeData: Readonly<Record<string, string>>;
}

/** A repo runners report that no admin added. */
export interface RepoSuggestionViewModel {
	readonly remote: string;
	readonly label: string;
	/** "Reported by Anna's agent". */
	readonly reportedBy: string;
	readonly addLabel: string;
}
