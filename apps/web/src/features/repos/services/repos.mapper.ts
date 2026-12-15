import type { CommandViewData, CommandViewItem } from "@/core/actions/command-view";
import { translate } from "@/core/i18n/translate";
import { shortRepo } from "@/shared/lib/repos";

/**
 * Where the chosen repo goes: a channel's repo (`channel.setRepo`), or the one of the thread the channel's New thread form
 * starts (#769, `newThread.setRepo`, by the channel's name).
 */
export type RepoTarget =
	| { readonly kind: "channel"; readonly channelId: string }
	| { readonly kind: "newThread"; readonly channel: string };

/** The repos to choose from: the ones the hub knows and the current one (even when no runner reports it any more), each once, by name. */
export function repoChoices(
	known: readonly string[],
	current: string,
): readonly { readonly repo: string; readonly label: string }[] {
	const repos = [...new Set([...known, ...(current === "" ? [] : [current])])]
		.filter((repo) => repo.trim() !== "")
		.toSorted((a, b) => shortRepo(a).localeCompare(shortRepo(b)) || a.localeCompare(b));
	const counts = new Map<string, number>();
	for (const repo of repos) {
		counts.set(shortRepo(repo), (counts.get(shortRepo(repo)) ?? 0) + 1);
	}
	// `acme/web-app` on two hosts is two repos: those show their whole remote.
	return repos.map((repo) => ({
		repo,
		label: (counts.get(shortRepo(repo)) ?? 0) > 1 ? repo : shortRepo(repo),
	}));
}

function actionFor(target: RepoTarget, repo: string) {
	switch (target.kind) {
		case "channel":
			return {
				actionId: "channel.setRepo",
				data: { channelId: target.channelId, repo },
				label: "actions.channel.setRepo",
			} as const;
		case "newThread":
			return {
				actionId: "newThread.setRepo",
				data: { channelName: target.channel, repo },
				label: "actions.newThread.setRepo",
			} as const;
	}
}

/**
 * The items of the `repos.channel` and `repos.composer` views of the command centre: the repos the hub knows, the
 * current one marked, and for a channel "No repo" (an empty repo clears it). `↵` runs the target's action with the
 * repo's remote. `known` is null while unread.
 */
export function toRepoViewData(input: {
	readonly known: readonly string[] | null;
	readonly current: string;
	readonly target: RepoTarget;
	readonly state: "loading" | "ready" | "failed";
}): CommandViewData {
	const { known, current, target, state } = input;
	if (!known) {
		return { state: state === "ready" ? "loading" : state, items: [] };
	}
	const items: CommandViewItem[] = repoChoices(known, current).map(({ repo, label }) => ({
		id: repo,
		label,
		hint: repo === current ? translate("repos.current", { repo }) : repo,
		actions: { primary: actionFor(target, repo) },
		detail: { repo },
	}));
	if (target.kind === "channel") {
		items.push({
			id: "none",
			label: translate("repos.none"),
			hint: current === "" ? translate("repos.noneCurrent") : translate("repos.noneHint"),
			actions: { primary: actionFor(target, "") },
		});
	}
	return { state: "ready", items };
}
