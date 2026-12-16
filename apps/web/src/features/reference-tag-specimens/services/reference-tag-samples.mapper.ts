import { type TranslationKey, translate } from "@/core/i18n/translate";
import { type OverviewReference, referenceTag } from "@/features/references";
import { linearReference, type Reference, referenceFromUrl } from "@/shared/lib/references";
import type {
	ReferenceTagSample,
	ReferenceTagSampleGroup,
	ReferenceTagSpecimens,
} from "../types/reference-tag-samples.types";

type SampleKind = "pull" | "issue" | "linear" | "either";

const base: OverviewReference = {
	kind: "pull_request",
	repo: "acme/web-app",
	number: 0,
	url: "",
	label: "",
	title: null,
	state: "unknown",
	source: null,
	author: null,
	reviewers: [],
	withheld: [],
	linkedBy: null,
	provider: null,
	status: null,
	stateType: null,
	assignee: null,
	priority: null,
	ci: null,
};

const titles: Record<SampleKind, TranslationKey> = {
	pull: "referenceTag.specimens.title.pull",
	issue: "referenceTag.specimens.title.issue",
	linear: "referenceTag.specimens.title.linear",
	either: "referenceTag.specimens.title.pull",
};

/** CI: passed, failed (2 of 5), running (3 of 5 done) and no check at all. */
const ciResults: readonly (OverviewReference["ci"] | null)[] = [
	{ state: "passed", done: 5, total: 5, failed: 0 },
	{ state: "failed", done: 5, total: 5, failed: 2 },
	{ state: "running", done: 3, total: 5, failed: 0 },
	null,
];

const pullStates = ["open", "draft", "merged", "closed"] as const;

/** Issue statuses (#761) by their kind, each in a team's word: GitHub's categories, a Linear team's state types. */
const kindsOn = {
	github: ["backlog", "planned", "started", "completed", "not_planned", "duplicate"],
	linear: ["unstarted", "started", "completed", "canceled"],
} as const;
const openKinds = new Set<string>(["backlog", "planned", "unstarted", "started"]);

const statusFields = (kind: (typeof kindsOn)[keyof typeof kindsOn][number]) => ({
	state: openKinds.has(kind) ? "open" : "closed",
	stateType: kind,
	status: translate(`referenceTag.specimens.status.${kind}`),
});

/** The item as the Overview has it, and the link a message has for it. */
function itemOf(
	kind: SampleKind,
	id: number,
	fields: Partial<OverviewReference>,
): { item: OverviewReference; reference: Reference } {
	if (kind === "linear") {
		const label = `ENG-${id}`;
		const url = `https://linear.app/acme/issue/${label}`;
		const reference = linearReference(url, `linear:${label}`);
		if (!reference) {
			throw new Error(`not a Linear issue: ${label}`);
		}
		const item = { ...base, ...fields, kind: "issue", repo: "ENG", number: id, url, label };
		return { item: { ...item, provider: "linear" }, reference };
	}
	const repo = fields.repo ?? base.repo;
	const path = kind === "pull" ? "pull" : "issues";
	const url = `https://github.com/${repo}/${path}/${id}`;
	const reference = referenceFromUrl(kind === "either" ? `${repo}#${id}` : url);
	if (!reference) {
		throw new Error(`not a reference: ${url}`);
	}
	const itemKind = kind === "pull" ? "pull_request" : kind;
	const item = { ...base, ...fields, kind: itemKind, number: id, url, label: reference.label };
	return { item: { ...item, provider: "github" }, reference };
}

/** One specimen: drawn by the same mapper the Overview and the thread's links use. */
function sample(
	kind: SampleKind,
	id: number,
	fields: Partial<OverviewReference>,
): ReferenceTagSample {
	const { item, reference } = itemOf(kind, id, fields);
	const tag = referenceTag(item);
	return {
		key: `${kind}-${id}`,
		reference,
		tag,
		subtitle: `${tag.kindLabel}${translate("overview.references.separator")}${translate(titles[kind])}`,
	};
}

const groupLabel = (kind: TranslationKey, label: string) =>
	`${translate(kind)}${translate("overview.references.separator")}${label}`;

/**
 * The reference tag's specimens (#729): every pull request state with every CI result (split), a GitHub issue's states
 * and statuses and a Linear issue's statuses (rail, #761), tags whose state is unknown, a pull request of a repo whose
 * name doesn't fit (#754), and a sentence with one of each kind in it.
 */
export function referenceTagSpecimens(): ReferenceTagSpecimens {
	let id = 810;
	const pulls: ReferenceTagSampleGroup[] = pullStates.map((state) => ({
		key: `pull-${state}`,
		label: groupLabel(
			"overview.references.kind.pull_request",
			translate(`overview.references.state.${state}`),
		),
		samples: ciResults.map((ci) => sample("pull", id++, { state, ci })),
	}));
	const groups: ReferenceTagSampleGroup[] = [
		...pulls,
		{
			key: "issue",
			label: translate("overview.references.kind.issue"),
			samples: [
				...(["open", "closed"] as const).map((state) => sample("issue", id++, { state })),
				...kindsOn.github.map((kind) => sample("issue", id++, statusFields(kind))),
			],
		},
		{
			key: "linear",
			label: translate("overview.references.kind.linear"),
			samples: kindsOn.linear.map((kind, index) =>
				sample("linear", 1234 + index, statusFields(kind)),
			),
		},
		{
			key: "unknown",
			label: translate("overview.references.state.unknown"),
			samples: [sample("pull", id++, {}), sample("either", id++, { kind: "either" })],
		},
		{
			key: "long",
			label: translate("referenceTag.specimens.longRepo"),
			samples: [
				sample("pull", id++, {
					repo: "acme/web-app-with-a-long-name",
					state: "open",
					ci: ciResults[1] ?? null,
				}),
			],
		},
	];
	return {
		description: translate("referenceTag.specimens.description"),
		groups,
		prose: {
			parts: [
				translate("referenceTag.specimens.prose.before"),
				translate("referenceTag.specimens.prose.middle"),
				translate("referenceTag.specimens.prose.and"),
				translate("referenceTag.specimens.prose.after"),
			],
			tags: [
				sample("pull", 900, { state: "merged", ci: ciResults[0] ?? null }),
				sample("linear", 1240, statusFields("started")),
				sample("issue", 640, { state: "open" }),
			],
		},
	};
}
