import { translate } from "@/core/i18n/translate";
import { itemKey } from "@/shared/lib/references";
import type { BadgeTone } from "@/shared/ui/badge";
import type { ReferenceStates } from "@/shared/ui/reference-link";
import type { OverviewReference, ReferenceRowViewModel } from "../types/reference.types";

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
};

/** A state in words and tone; null for `unknown` and for a state a newer hub adds. */
function stateOf(state: string): { readonly label: string; readonly tone: BadgeTone } | null {
	const known = referenceStates[state];
	return known ? { label: translate(known.key), tone: known.tone } : null;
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
	const kind = referenceKinds[item.kind];
	const linkedBy = item.linkedBy ? linkedByKeys[item.linkedBy] : undefined;
	return {
		key: item.url,
		label: item.label,
		title: item.title,
		url: item.url,
		kindLabel: kind ? translate(kind) : translate("overview.references.kind.either"),
		state: stateOf(item.state) ?? {
			label: translate("overview.references.state.unknown"),
			tone: "neutral",
		},
		people: peopleOf(item),
		linkedBy: linkedBy ? translate(linkedBy) : null,
		withheld: item.withheld.length > 0 ? translate("overview.references.withheld") : null,
	};
}

/**
 * The state of each item the thread references that the hub knows, by `itemKey`: the pills beside links in its
 * messages. A reference whose state is unknown has none.
 */
export function toReferenceStates(references: readonly OverviewReference[]): ReferenceStates {
	const out: Record<string, { readonly label: string; readonly tone: BadgeTone }> = {};
	for (const item of references) {
		const state = stateOf(item.state);
		if (state) {
			out[itemKey(item.repo, item.number)] = state;
		}
	}
	return out;
}
