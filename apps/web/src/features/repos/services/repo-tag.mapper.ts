import { translate } from "@/core/i18n/translate";
import { shortRepo } from "@/shared/lib/repos";
import type { ChannelRepoTagViewModel, ThreadRepoLineViewModel } from "../types/repos.types";

/**
 * The tag of a channel's repo (#604): the repo in short form, or, for a member who may set one, a muted "No repo · Set
 * repo". `null` when there is nothing to show: no repo and a viewer who can't set one (the hub decides: any member
 * may, `set_channel_repo`).
 */
export function toChannelRepoTag(repo: string, canSet: boolean): ChannelRepoTagViewModel | null {
	if (repo) {
		const short = shortRepo(repo);
		return {
			repo,
			label: short,
			ariaLabel: translate("repos.tag.label", { repo: short }),
			hint: translate("repos.tag.hint", { repo: short }),
		};
	}
	return canSet
		? {
				repo,
				label: translate("repos.tag.none"),
				ariaLabel: translate("repos.tag.noneLabel"),
				hint: translate("repos.noneHint"),
			}
		: null;
}

/** The line above the composer when a thread starts in `chosen`; `null` while the thread follows the channel's repo. */
export function toThreadRepoLine(chosen: string): ThreadRepoLineViewModel | null {
	return chosen
		? {
				repo: chosen,
				text: translate("repos.thread.line", { repo: shortRepo(chosen) }),
				changeLabel: translate("repos.thread.change"),
			}
		: null;
}
