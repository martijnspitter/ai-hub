import { type TranslationKey, translate } from "@/core/i18n/translate";
import { linearReference, type Reference, referenceFromUrl } from "@/shared/lib/references";
import type {
	ReferenceTagCI,
	ReferenceTagKind,
	ReferenceTagState,
	ReferenceTagVariant,
} from "@/shared/ui/reference-tag";
import type {
	ReferenceTagSample,
	ReferenceTagSampleGroup,
	ReferenceTagSpecimens,
} from "../types/reference-tag-samples.types";

type StateSample = { key: string } & ReferenceTagState;

const state = (
	key: string,
	label: TranslationKey,
	tone: ReferenceTagState["tone"],
	icon: ReferenceTagState["icon"],
): StateSample => ({ key, label: translate(label), tone, icon });

/** A pull request's states: open, draft, merged and closed, each with its own glyph. */
const pullStates = () => [
	state("open", "overview.references.state.open", "success", "pullRequest"),
	state("draft", "overview.references.state.draft", "neutral", "pullRequestDraft"),
	state("merged", "overview.references.state.merged", "accent", "pullRequestMerged"),
	state("closed", "overview.references.state.closed", "danger", "pullRequestClosed"),
];

/** A GitHub issue: closed is done or not planned, so it is quiet, not red. */
const issueStates = () => [
	state("open", "overview.references.state.open", "success", "issue"),
	state("closed", "overview.references.state.closed", "neutral", "done"),
];

/**
 * A Linear issue: the team's own words. The hub says only open or closed (ADR-0037), so every open status shares a glyph,
 * and so do Done and Canceled.
 */
const linearStates = () => [
	state("todo", "workshop.referenceTag.linear.todo", "accent", "linearOpen"),
	state("started", "workshop.referenceTag.linear.started", "accent", "linearOpen"),
	state("done", "workshop.referenceTag.linear.done", "neutral", "done"),
	state("canceled", "workshop.referenceTag.linear.canceled", "neutral", "done"),
];

/** CI: passed, failed (2 of 5), running (3 of 5 done) and no check at all. */
const ciResults = (): readonly (ReferenceTagCI | null)[] => [
	{
		status: "passed",
		label: translate("overview.references.ci.passed"),
		short: translate("workshop.referenceTag.ci"),
	},
	{
		status: "failed",
		label: translate("overview.references.ci.failed", { failed: 2, total: 5 }),
		short: translate("workshop.referenceTag.ciCount", { count: 2, total: 5 }),
	},
	{
		status: "running",
		label: translate("overview.references.ci.running", { done: 3, total: 5 }),
		short: translate("workshop.referenceTag.ciCount", { count: 3, total: 5 }),
	},
	null,
];

const kinds: Record<ReferenceTagKind, { label: TranslationKey; title: TranslationKey }> = {
	pull: {
		label: "overview.references.kind.pull_request",
		title: "workshop.referenceTag.title.pull",
	},
	issue: { label: "overview.references.kind.issue", title: "workshop.referenceTag.title.issue" },
	linear: { label: "overview.references.kind.linear", title: "workshop.referenceTag.title.linear" },
	either: { label: "overview.references.kind.either", title: "workshop.referenceTag.title.pull" },
};

function referenceOf(kind: ReferenceTagKind, id: number): Reference {
	const reference =
		kind === "linear"
			? linearReference(`https://linear.app/acme/issue/ENG-${id}`, `linear:ENG-${id}`)
			: referenceFromUrl(
					kind === "either"
						? `acme/web-app#${id}`
						: `https://github.com/acme/web-app/${kind === "pull" ? "pull" : "issues"}/${id}`,
				);
	if (!reference) {
		throw new Error(`not a reference: ${kind} ${id}`);
	}
	return reference;
}

function sample(
	kind: ReferenceTagKind,
	id: number,
	tagState: StateSample | null,
	ci: ReferenceTagCI | null,
): ReferenceTagSample {
	const kindLabel = translate(kinds[kind].label);
	return {
		key: `${kind}-${id}`,
		kind,
		kindLabel,
		reference: referenceOf(kind, id),
		subtitle: `${kindLabel}${translate("overview.references.separator")}${translate(kinds[kind].title)}`,
		state: tagState && { label: tagState.label, tone: tagState.tone, icon: tagState.icon },
		ci,
	};
}

const groupLabel = (kind: ReferenceTagKind, label: string) =>
	`${translate(kinds[kind].label)}${translate("overview.references.separator")}${label}`;

/**
 * The reference tag's specimens (#729): every pull request state with every CI result, a GitHub issue's states, a
 * Linear issue's, and a tag whose state is unknown; and a sentence with one of each kind in it.
 */
export function referenceTagSpecimens(): ReferenceTagSpecimens {
	const ci = ciResults();
	let id = 810;
	const pulls: ReferenceTagSampleGroup[] = pullStates().map((pull) => ({
		key: `pull-${pull.key}`,
		label: groupLabel("pull", pull.label),
		samples: ci.map((result) => sample("pull", id++, pull, result)),
	}));
	const groups: ReferenceTagSampleGroup[] = [
		...pulls,
		{
			key: "issue",
			label: translate("overview.references.kind.issue"),
			samples: issueStates().map((issue) => sample("issue", id++, issue, null)),
		},
		{
			key: "linear",
			label: translate("overview.references.kind.linear"),
			samples: linearStates().map((linear, index) => sample("linear", 1234 + index, linear, null)),
		},
		{
			key: "unknown",
			label: translate("overview.references.state.unknown"),
			samples: [sample("pull", id++, null, null), sample("either", id++, null, null)],
		},
	];
	const [merged, linear, issue] = [
		sample("pull", 900, pullStates()[2] ?? null, ci[0] ?? null),
		sample("linear", 1240, linearStates()[1] ?? null, null),
		sample("issue", 640, issueStates()[0] ?? null, null),
	];
	const variants: readonly ReferenceTagVariant[] = ["chip", "split", "rail"];
	return {
		variants: variants.map((variant) => ({
			variant,
			name: translate(`workshop.referenceTag.${variant}`),
			description: translate(`workshop.referenceTag.${variant}.description`),
		})),
		groups,
		prose: {
			parts: [
				translate("workshop.referenceTag.prose.before"),
				translate("workshop.referenceTag.prose.middle"),
				translate("workshop.referenceTag.prose.and"),
				translate("workshop.referenceTag.prose.after"),
			],
			tags: [merged, linear, issue],
		},
	};
}
