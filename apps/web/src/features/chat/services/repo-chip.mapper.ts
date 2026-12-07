import { translate } from "@/core/i18n/translate";
import { formatBinding } from "@/shared/lib/chord";
import { isMacPlatform } from "@/shared/lib/platform";
import { shortRepo } from "@/shared/lib/repos";

/** The chord of `composer.chooseRepo` (see `actions/composer.action.ts`). */
export const chooseRepoBinding = "mod+shift+g";

/** What the composer's repo chip is when a new thread is started (#522). */
export interface RepoChipViewModel {
	/** The chip's text: the short form of the repo (`acme/web-app`), or "none". */
	readonly label: string;
	/** What it says on hover: the whole remote, and how to choose another repo. */
	readonly hint: string;
	/** The repo itself, a normalised remote, "" for none. */
	readonly repo: string;
}

/**
 * The chip of a new thread's composer: the repo chosen for the thread, else the channel's. `chosen` and `channelRepo`
 * are normalised remotes, "" when there is none.
 */
export function toRepoChip(chosen: string, channelRepo: string): RepoChipViewModel {
	const repo = chosen || channelRepo;
	const keys = formatBinding(chooseRepoBinding, isMacPlatform()).join("");
	return {
		repo,
		label: repo
			? translate("chat.repo.label", { repo: shortRepo(repo) })
			: translate("chat.repo.none"),
		hint: translate("chat.repo.hint", { keys }),
	};
}

/**
 * The repo a new thread is posted with: the one chosen, when it is not the channel's own (which the thread follows
 * anyway), else nothing.
 */
export function repoToSend(chosen: string, channelRepo: string): string | undefined {
	return chosen !== "" && chosen !== channelRepo ? chosen : undefined;
}
