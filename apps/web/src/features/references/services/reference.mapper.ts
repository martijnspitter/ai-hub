import { translate } from "@/core/i18n/translate";
import { isWebLink } from "@/shared/lib/guards";
import { itemKey, linearItemKey } from "@/shared/lib/references";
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
}

const pull: KindWords = { kind: "pull", label: "overview.references.kind.pull_request" };
const issue: KindWords = { kind: "issue", label: "overview.references.kind.issue" };
const either: KindWords = { kind: "either", label: "overview.references.kind.either" };
const linear: KindWords = { kind: "issue", label: "overview.references.kind.linear" };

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
type TagSource = Pick<OverviewReference, "kind" | "state" | "provider" | "status" | "ci">;

const isLinear = (item: Pick<OverviewReference, "provider">) => item.provider === "linear";

/**
 * A pull request's CI (#646) as the tag shows it: its result, "CI failed · 2 of 5" for hover and assistive technology,
 * and "2/5" in the tag. Null when the hub knows of no check, for an issue, and for a state a newer hub adds.
 */
function ciOf(item: TagSource): ReferenceTagCI | null {
	const ci = item.ci;
	if (!ci || isLinear(item)) {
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

/**
 * A Linear issue's state is the team's own word for its status ("In progress"); the tone says whether it is still open
 * or completed or canceled (ADR-0037, #643). A hub that sends no status gets the plain state.
 */
function linearStateOf(item: TagSource): ReferenceTagState | null {
	if (item.state !== "open" && item.state !== "closed") {
		return null;
	}
	const tone: BadgeTone = item.state === "open" ? "accent" : "neutral";
	return {
		label: item.status || (stateOf(item.state, "issue")?.label ?? ""),
		tone,
		icon: issueIcon(item.state),
	};
}

/**
 * The item as one reference tag (#729): a pull request (split: its state and CI), an issue, GitHub or Linear (rail:
 * its state, the circle dot or, once closed, the check), or an item of unknown kind. The state is null when the hub says `unknown` or one we don't know.
 */
export function referenceTag(item: TagSource): ReferenceTagViewModel {
	const ci = ciOf(item);
	const { kind, label } = kindOf(item, ci);
	return {
		kind,
		kindLabel: translate(label),
		state: isLinear(item) ? linearStateOf(item) : stateOf(item.state, kind),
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

/**
 * A pull request or issue as its tag (its state and CI), its title, who opened it and who was asked to review, and how
 * it was linked (#636, #729). A state the hub says as `unknown` (or one we don't know) leaves the tag without its
 * state; a field left out because it held a secret says "withheld: secret detected" (never what it held).
 */
export function referenceRow(item: OverviewReference): ReferenceRowViewModel {
	const linkedBy = item.linkedBy ? linkedByKeys[item.linkedBy] : undefined;
	const tag = referenceTag(item);
	return {
		key: item.url,
		label: item.label,
		title: item.title,
		url: item.url,
		itemKey: isLinear(item) ? linearItemKey(item.label) : itemKey(item.repo, item.number),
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
