import { translate } from "@/core/i18n/translate";
import type {
	OrgRepo,
	RepoRemoval,
	RepoRowViewModel,
	RepoSuggestion,
	RepoSuggestionViewModel,
} from "../types/repos.types";
import { repoChoices } from "./repos.mapper";

const dayFormat = new Intl.DateTimeFormat("en-US", {
	year: "numeric",
	month: "short",
	day: "numeric",
	timeZone: "UTC",
});

/** The short form of each remote (`acme/web-app`); the whole remote where two hosts share one. */
function labelsOf(remotes: readonly string[]): ReadonlyMap<string, string> {
	return new Map(repoChoices(remotes, "").map(({ repo, label }) => [repo, label]));
}

/** The org's list as rows: who added each repo, and when. */
export function toRepoRows(
	repos: readonly OrgRepo[],
	people: Readonly<Record<string, string>>,
): RepoRowViewModel[] {
	const labels = labelsOf(repos.map((repo) => repo.remote));
	return repos.map((repo) => {
		const label = labels.get(repo.remote) ?? repo.remote;
		const day = dayFormat.format(new Date(repo.addedAt));
		const who = people[repo.addedBy];
		return {
			id: repo.id,
			name: repo.name,
			label,
			remote: repo.remote,
			defaultBranch: repo.defaultBranch,
			added: who
				? translate("repos.settings.addedBy", { who, when: day })
				: translate("repos.settings.added", { when: day }),
			addedAt: repo.addedAt,
			removeLabel: translate("repos.settings.removeLabel", { repo: label }),
			removeData: { repoId: repo.id, remote: repo.remote, label },
		};
	});
}

/** The suggestions as rows: each with the agents that report it. */
export function toSuggestionRows(
	suggestions: readonly RepoSuggestion[],
): RepoSuggestionViewModel[] {
	const labels = labelsOf(suggestions.map((suggestion) => suggestion.remote));
	return suggestions.map((suggestion) => {
		const label = labels.get(suggestion.remote) ?? suggestion.remote;
		return {
			remote: suggestion.remote,
			label,
			reportedBy: translate("repos.settings.reportedBy", {
				agents: suggestion.reportedBy.map((agent) => agent.name).join(", "),
			}),
			addLabel: translate("repos.settings.addSuggestionLabel", { repo: label }),
		};
	});
}

/** What the dialog says while an admin confirms a removal. */
export function toRemovalDialog(removal: RepoRemoval | null): {
	title: string;
	description: string;
} {
	return removal
		? {
				title: translate("repos.settings.removeTitle", { repo: removal.label }),
				description: translate("repos.settings.removeLost", { remote: removal.remote }),
			}
		: { title: "", description: "" };
}
