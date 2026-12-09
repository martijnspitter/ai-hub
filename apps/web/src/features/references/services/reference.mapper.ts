import { translate } from "@/core/i18n/translate";
import { isWebLink } from "@/shared/lib/guards";
import { itemKey, linearItemKey } from "@/shared/lib/references";
import type { BadgeTone } from "@/shared/ui/badge";
import type { ReferenceStates } from "@/shared/ui/reference-link";
import type { CIBadge, OverviewReference, ReferenceRowViewModel } from "../types/reference.types";

const referenceKinds: Record<string, Parameters<typeof translate>[0]> = {
	pull_request: "overview.references.kind.pull_request",
	issue: "overview.references.kind.issue",
	either: "overview.references.kind.either",
};

const referenceStates: Record<string, { key: Parameters<typeof translate>[0]; tone: BadgeTone }> = {
	open: { key: "overview.references.state.open", tone: "success" },
	draft: { key: "overview.references.state.draft", tone: "neutral" },
	merged: { key: "overview.references.state.merged", tone: "accent" },
	closed: { key: "overview.references.state.closed", tone: "danger" },
};

const linkedByKeys: Record<string, Parameters<typeof translate>[0]> = {
	message: "overview.references.linkedBy.message",
	branch: "overview.references.linkedBy.branch",
	issue: "overview.references.linkedBy.issue",
	link: "overview.references.linkedBy.link",
};

const isLinear = (item: OverviewReference) => item.provider === "linear";

/**
 * A pull request's CI as a badge (#646): "CI passed", "CI failed · 2 of 5", "CI running · 3/5". Null when the hub knows
 * of no check, for an issue, and for a state a newer hub adds.
 */
function ciBadgeOf(item: OverviewReference): CIBadge | null {
	const ci = item.ci;
	if (!ci || isLinear(item)) {
		return null;
	}
	switch (ci.state) {
		case "passed":
			return { label: translate("overview.references.ci.passed"), tone: "success" };
		case "failed":
			return {
				label: translate("overview.references.ci.failed", { failed: ci.failed, total: ci.total }),
				tone: "danger",
			};
		case "running":
			return {
				label: translate("overview.references.ci.running", { done: ci.done, total: ci.total }),
				tone: "warning",
			};
		default:
			return null;
	}
}

/** A state in words and tone; null for `unknown` and for a state a newer hub adds. */
function stateOf(state: string): { readonly label: string; readonly tone: BadgeTone } | null {
	const known = referenceStates[state];
	return known ? { label: translate(known.key), tone: known.tone } : null;
}

/**
 * A Linear issue's state is the team's own word for its status ("In progress"); the pill's tone says whether it is
 * still open or completed or canceled (ADR-0037, #643). A hub that sends no status gets the plain state.
 */
function linearStateOf(
	item: OverviewReference,
): { readonly label: string; readonly tone: BadgeTone } | null {
	if (item.state !== "open" && item.state !== "closed") {
		return null;
	}
	const tone: BadgeTone = item.state === "open" ? "accent" : "neutral";
	return { label: item.status || (stateOf(item.state)?.label ?? ""), tone };
}

const stateOfItem = (item: OverviewReference) =>
	isLinear(item) ? linearStateOf(item) : stateOf(item.state);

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
 * A pull request or issue with its state, title, who opened it and who was asked to review, and how it was linked
 * (#636). A state the hub says as `unknown` (or one we don't know) says so; a field left out because it held a secret
 * says "withheld: secret detected" (never what it held).
 */
export function referenceRow(item: OverviewReference): ReferenceRowViewModel {
	const kind = isLinear(item) ? "overview.references.kind.linear" : referenceKinds[item.kind];
	const linkedBy = item.linkedBy ? linkedByKeys[item.linkedBy] : undefined;
	return {
		key: item.url,
		label: item.label,
		title: item.title,
		url: item.url,
		kindLabel: kind ? translate(kind) : translate("overview.references.kind.either"),
		linearKey: isLinear(item) ? item.label : null,
		state: stateOfItem(item) ?? {
			label: translate("overview.references.state.unknown"),
			tone: "neutral",
		},
		ci: ciBadgeOf(item),
		people: peopleOf(item),
		linearFacts: linearFactsOf(item),
		linkedBy: linkedBy ? translate(linkedBy) : null,
		withheld: item.withheld.length > 0 ? translate("overview.references.withheld") : null,
	};
}

/**
 * The state of each item the thread references that the hub knows, by `itemKey`: the pills beside links in its
 * messages. A reference whose state is unknown has none.
 */
export function toReferenceStates(references: readonly OverviewReference[]): ReferenceStates {
	const out: Record<string, ReferenceStates[string]> = {};
	for (const item of references) {
		const state = stateOfItem(item);
		if (!state) {
			continue;
		}
		if (isLinear(item)) {
			out[linearItemKey(item.label)] = isWebLink(item.url) ? { ...state, url: item.url } : state;
		} else {
			const ci = ciBadgeOf(item);
			out[itemKey(item.repo, item.number)] = ci ? { ...state, ci } : state;
		}
	}
	return out;
}
