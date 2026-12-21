import { translate } from "@/core/i18n/translate";
import { isWebLink } from "@/shared/lib/guards";
import { commitKey, itemKey, linearItemKey } from "@/shared/lib/references";
import type { BadgeTone } from "@/shared/ui/badge";
import type { IconName } from "@/shared/ui/icon";
import type { ReferenceStates } from "@/shared/ui/reference-link";
import type {
	ReferenceTagCI,
	ReferenceTagKind,
	ReferenceTagState,
	ReferenceTagViewModel,
} from "@/shared/ui/reference-tag";
import type { OverviewReference, ReferenceRowViewModel } from "../types/reference.types";

type Key = Parameters<typeof translate>[0];

interface KindWords {
	readonly kind: ReferenceTagKind;
	readonly label: Key;
	/** "acme/web-app#812, pull request on GitHub": the tag's full name (#754). */
	readonly name: Key;
}

const pull: KindWords = {
	kind: "pull",
	label: "overview.references.kind.pull_request",
	name: "overview.references.name.pull_request",
};
const issue: KindWords = {
	kind: "issue",
	label: "overview.references.kind.issue",
	name: "overview.references.name.issue",
};
const either: KindWords = {
	kind: "either",
	label: "overview.references.kind.either",
	name: "overview.references.name.either",
};
const commit: KindWords = {
	kind: "commit",
	label: "overview.references.kind.commit",
	name: "overview.references.name.commit",
};
const linear: KindWords = {
	kind: "issue",
	label: "overview.references.kind.linear",
	name: "overview.references.name.linear",
};

/** A state in words, its tone, and a pull request's glyph for it. A closed issue is done or not planned: quiet, not red. */
const referenceStates: Record<
	string,
	{ key: Key; tone: BadgeTone; issueTone?: BadgeTone; icon: IconName }
> = {
	open: { key: "overview.references.state.open", tone: "success", icon: "pullRequest" },
	draft: { key: "overview.references.state.draft", tone: "neutral", icon: "pullRequestDraft" },
	merged: { key: "overview.references.state.merged", tone: "accent", icon: "pullRequestMerged" },
	closed: {
		key: "overview.references.state.closed",
		tone: "danger",
		issueTone: "neutral",
		icon: "pullRequestClosed",
	},
};

const linkedByKeys: Record<string, Key> = {
	message: "overview.references.linkedBy.message",
	branch: "overview.references.linkedBy.branch",
	issue: "overview.references.linkedBy.issue",
	link: "overview.references.linkedBy.link",
};

/** What a reference tag is drawn from: the Overview's item, or an event line's card (#729). */
type TagSource = Pick<
	OverviewReference,
	"kind" | "repo" | "number" | "state" | "provider" | "status" | "stateType" | "ci" | "title"
> & {
	/** A commit's sha (#850), as the hub has it, and its label (`acme/web-app@4e1c9d2`). */
	readonly sha?: string | null;
	readonly label?: string;
	/** The fields the hub left out because they held a secret; a `title` among them is never drawn (#835). */
	readonly withheld?: readonly string[];
};

const isLinear = (item: Pick<OverviewReference, "provider">) => item.provider === "linear";
const isCommit = (item: Pick<OverviewReference, "kind">) => item.kind === "commit";

/** The short sha a commit's label shows: its first 7 characters; from its label (`acme/web-app@4e1c9d2`) when the hub sent no sha. */
const shortSha = (item: TagSource): string =>
	(item.sha ?? item.label?.slice(item.label.lastIndexOf("@") + 1) ?? "").slice(0, 7);

/** The commit's key, as `Reference.key` of a link in a message has it. */
const commitKeyOf = (item: Pick<OverviewReference, "repo"> & { readonly sha?: string | null }) =>
	commitKey(item.repo, item.sha ?? "");

/**
 * A pull request's CI (#646) as the tag shows it: its result, "CI failed · 2 of 5" for hover and assistive technology,
 * and "2/5" in the tag. Null when the hub knows of no check, for an issue, and for a state a newer hub adds.
 */
function ciOf(item: TagSource): ReferenceTagCI | null {
	const ci = item.ci;
	if (!ci || isLinear(item) || isCommit(item)) {
		return null;
	}
	switch (ci.state) {
		case "passed":
			return {
				status: "passed",
				label: translate("overview.references.ci.passed"),
				short: translate("overview.references.ci.short"),
			};
		case "failed":
			return {
				status: "failed",
				label: translate("overview.references.ci.failed", { failed: ci.failed, total: ci.total }),
				short: translate("overview.references.ci.count", { count: ci.failed, total: ci.total }),
			};
		case "running":
			return {
				status: "running",
				label: translate("overview.references.ci.running", { done: ci.done, total: ci.total }),
				short: translate("overview.references.ci.count", { count: ci.done, total: ci.total }),
			};
		default:
			return null;
	}
}

/**
 * What the tag says it is. A Linear issue is an issue; an item written `owner/repo#12` whose state or CI only a pull
 * request has is a pull request.
 */
function kindOf(item: TagSource, ci: ReferenceTagCI | null): KindWords {
	if (isLinear(item)) {
		return linear;
	}
	if (isCommit(item)) {
		return commit;
	}
	if (item.kind === "pull_request") {
		return pull;
	}
	if (item.kind === "issue") {
		return issue;
	}
	return ci !== null || item.state === "draft" || item.state === "merged" ? pull : either;
}

/** A GitHub state in words and tone; null for `unknown` and for a state a newer hub adds. */
function stateOf(state: string, kind: ReferenceTagKind): ReferenceTagState | null {
	const known = referenceStates[state];
	if (!known) {
		return null;
	}
	const label = translate(known.key);
	if (kind === "pull") {
		return { label, tone: known.tone, icon: known.icon };
	}
	if (kind === "issue") {
		return { label, tone: known.issueTone ?? known.tone, icon: issueIcon(state) };
	}
	return { label, tone: known.tone };
}

/** An issue's glyph, GitHub's and Linear's alike: the circle dot while it is open, the check once it is closed. */
const issueIcon = (state: string): IconName => (state === "closed" ? "done" : "issue");

type StatusLook = Pick<ReferenceTagState, "tone" | "icon">;

const waiting: StatusLook = { tone: "neutral", icon: "issue" };
const started: StatusLook = { tone: "accent", icon: "issue" };
const completed: StatusLook = { tone: "success", icon: "done" };
const dropped: StatusLook = { tone: "neutral", icon: "done" };

/**
 * An issue status's look by what kind of status it is (#761): GitHub's categories and Linear's state types alike, never by
 * its name (a team or a repo can rename it). Waiting (in triage, the backlog, planned, not started) is quiet, started is
 * the accent, completed is a success, and not planned, a duplicate or canceled is closed but quiet.
 */
const statusLooks: Readonly<Record<string, StatusLook>> = {
	triage: waiting,
	backlog: waiting,
	planned: waiting,
	unstarted: waiting,
	started,
	completed,
	not_planned: dropped,
	duplicate: dropped,
	canceled: dropped,
};

/** Today's look of an issue without a status we know the kind of: open or closed, Linear's open in the accent. */
function plainIssueState(item: TagSource): ReferenceTagState | null {
	const plain = stateOf(item.state, "issue");
	if (!plain) {
		return null;
	}
	if (!isLinear(item)) {
		return plain;
	}
	return { ...plain, tone: item.state === "open" ? "accent" : "neutral" };
}

/**
 * An issue's state, GitHub's and Linear's alike (#761): its status in the provider's own word ("In progress") with the
 * tone and glyph of its kind (`stateType`). A status of a kind we don't know keeps its word with the open or closed
 * look; without a status the tag says open or closed (ADR-0037, #643).
 */
function issueStatusOf(item: TagSource): ReferenceTagState | null {
	const look = item.status && item.stateType ? statusLooks[item.stateType] : undefined;
	if (item.status && look) {
		return { label: item.status, ...look };
	}
	const plain = plainIssueState(item);
	return plain && item.status ? { ...plain, label: item.status } : plain;
}

/** The repo without its owner: `acme/web-app` → `web-app`. */
const repoName = (repo: string): string => repo.slice(repo.lastIndexOf("/") + 1);

/** The title the tag draws (#835): null while unknown, empty or withheld (a secret never reaches the page, even if the title came). */
function titleOf(item: TagSource): string | null {
	const title = item.title?.trim() ?? "";
	return title === "" || item.withheld?.includes("title") ? null : title;
}

/**
 * The tag's short label and full name (#754): a pull request (or an item that may be one) by its repo without the owner
 * and its number (`web-app#812`), a GitHub issue by its number (`#826`), a Linear issue by its key (`ENG-1235`); the
 * full name says all of it ("acme/web-app#812, pull request on GitHub"), and the title when there is one
 * ("acme/web-app#812 Fix the login, pull request on GitHub", #835).
 */
function labelOf(
	item: TagSource,
	words: KindWords,
	title: string | null,
): Pick<ReferenceTagViewModel, "label" | "name"> {
	if (words.kind === "commit") {
		const sha = shortSha(item);
		const full = `${item.repo}@${sha}`;
		return {
			label: { repo: repoName(item.repo), number: `@${sha}` },
			name: translate(words.name, { item: title ? `${full} ${title}` : full }),
		};
	}
	const linearIssue = isLinear(item);
	const full = linearIssue ? `${item.repo}-${item.number}` : `${item.repo}#${item.number}`;
	const label = linearIssue
		? { repo: "", number: full }
		: { repo: words.kind === "issue" ? "" : repoName(item.repo), number: `#${item.number}` };
	return { label, name: translate(words.name, { item: title ? `${full} ${title}` : full }) };
}

/** A commit has no state (always `unknown`), whatever a hub says. */
function stateFor(item: TagSource, kind: ReferenceTagKind): ReferenceTagState | null {
	if (kind === "commit") {
		return null;
	}
	return kind === "issue" ? issueStatusOf(item) : stateOf(item.state, kind);
}

/**
 * The item as one reference tag (#729): a pull request (split: its state and CI), an issue, GitHub or Linear (rail:
 * its status, the circle dot or, once done, the check), or an item of unknown kind, each with its provider's mark and
 * its short label (#754). The state is null when the hub says `unknown` or one we don't know.
 */
export function referenceTag(item: TagSource): ReferenceTagViewModel {
	const ci = ciOf(item);
	const words = kindOf(item, ci);
	const linearIssue = isLinear(item);
	const title = titleOf(item);
	return {
		kind: words.kind,
		kindLabel: translate(words.label),
		provider: linearIssue ? "linear" : "github",
		providerLabel: translate(
			linearIssue ? "overview.references.provider.linear" : "overview.references.provider.github",
		),
		...labelOf(item, words, title),
		title,
		state: stateFor(item, words.kind),
		ci,
	};
}

/** "Assigned to anna · High priority": only what the issue says. */
function linearFactsOf(item: OverviewReference): string | null {
	if (!isLinear(item)) {
		return null;
	}
	const parts = [
		item.assignee && translate("overview.references.assignee", { name: item.assignee }),
		item.priority &&
			(item.priority === "No priority"
				? translate("overview.references.priority.none")
				: translate("overview.references.priority", { priority: item.priority })),
	].filter((part): part is string => typeof part === "string" && part !== "");
	return parts.length > 0 ? parts.join(translate("overview.references.separator")) : null;
}

/** "Opened by anna · Review asked of bob, carol": only what the live state says. */
function peopleOf(item: OverviewReference): string | null {
	const parts = [
		item.author && translate("overview.references.author", { name: item.author }),
		item.reviewers.length > 0 &&
			translate("overview.references.reviewers", { names: item.reviewers.join(", ") }),
	].filter((part): part is string => typeof part === "string");
	return parts.length > 0 ? parts.join(translate("overview.references.separator")) : null;
}

/** The key a link in a message has for the item: `acme/web-app#12`, `linear:ENG-1234`, `acme/web-app@4e1c9d2`. */
function itemKeyOf(item: OverviewReference): string {
	if (isLinear(item)) {
		return linearItemKey(item.label);
	}
	return isCommit(item) ? commitKeyOf(item) : itemKey(item.repo, item.number);
}

/**
 * A pull request or issue as its tag (its title, state and CI), who opened it and who was asked to review, and how
 * it was linked (#636, #729). A state the hub says as `unknown` (or one we don't know) leaves the tag without its
 * state; a field left out because it held a secret says "withheld: secret detected" (never what it held).
 */
export function referenceRow(item: OverviewReference): ReferenceRowViewModel {
	const linkedBy = item.linkedBy ? linkedByKeys[item.linkedBy] : undefined;
	const tag = referenceTag(item);
	return {
		key: item.url,
		url: item.url,
		itemKey: itemKeyOf(item),
		tag,
		linearKey: isLinear(item) ? item.label : null,
		people: peopleOf(item),
		linearFacts: linearFactsOf(item),
		linkedBy: linkedBy ? translate(linkedBy) : null,
		withheld: item.withheld.length > 0 ? translate("overview.references.withheld") : null,
	};
}

/**
 * Each item the thread references whose state the hub knows, by `itemKey`, as its tag: what a link in its messages
 * shows (#729). A reference whose state is unknown has none, so its link stays a plain link.
 */
export function toReferenceStates(references: readonly OverviewReference[]): ReferenceStates {
	const out: Record<string, ReferenceStates[string]> = {};
	for (const item of references) {
		const tag = referenceTag(item);
		if (isCommit(item)) {
			// No state to wait for: a commit is a tag as soon as the hub lists it, with its title once it opened the diff.
			out[commitKeyOf(item)] = { tag };
			continue;
		}
		if (!tag.state) {
			continue;
		}
		if (isLinear(item)) {
			out[linearItemKey(item.label)] = isWebLink(item.url) ? { tag, url: item.url } : { tag };
		} else {
			out[itemKey(item.repo, item.number)] = { tag };
		}
	}
	return out;
}
