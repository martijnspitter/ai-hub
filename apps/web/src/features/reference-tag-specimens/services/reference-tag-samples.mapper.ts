import { type TranslationKey, translate } from "@/core/i18n/translate";
import { type OverviewReference, referenceTag } from "@/features/references";
import { linearReference, type Reference, referenceFromUrl } from "@/shared/lib/references";
import type {
	ReferenceTagProse,
	ReferenceTagSample,
	ReferenceTagSampleGroup,
	ReferenceTagSpecimens,
} from "../types/reference-tag-samples.types";

type SampleKind = "pull" | "issue" | "linear" | "either" | "commit";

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

/** The titles the title specimens give each kind: one that fits the max width, one that doesn't. */
const titles: Record<SampleKind, { fits: TranslationKey; long: TranslationKey }> = {
	pull: {
		fits: "referenceTag.specimens.title.pull",
		long: "referenceTag.specimens.title.pull.long",
	},
	issue: {
		fits: "referenceTag.specimens.title.issue",
		long: "referenceTag.specimens.title.issue.long",
	},
	linear: {
		fits: "referenceTag.specimens.title.linear",
		long: "referenceTag.specimens.title.linear.long",
	},
	either: {
		fits: "referenceTag.specimens.title.pull",
		long: "referenceTag.specimens.title.pull.long",
	},
	commit: {
		fits: "referenceTag.specimens.title.commit",
		long: "referenceTag.specimens.title.commit.long",
	},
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
	if (kind === "commit") {
		// A commit's id is the sample's number: its sha is that, in hex, padded to the shortest sha.
		const sha = id.toString(16).padStart(7, "0");
		const url = `https://github.com/${repo}/commit/${sha}`;
		const reference = referenceFromUrl(url);
		if (!reference) {
			throw new Error(`not a commit: ${url}`);
		}
		const item = {
			...base,
			...fields,
			kind: "commit",
			number: 0,
			sha,
			url,
			label: reference.label,
		};
		return { item: { ...item, provider: "github" }, reference };
	}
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
		subtitle: tag.kindLabel,
	};
}

/** A sample whose item has a title: the one that fits, or the one that doesn't. */
const titled = (
	kind: SampleKind,
	id: number,
	size: "fits" | "long",
	fields: Partial<OverviewReference> = {},
) => sample(kind, id, { title: translate(titles[kind][size]), ...fields });

const groupLabel = (kind: TranslationKey, label: string) =>
	`${translate(kind)}${translate("overview.references.separator")}${label}`;

const proseParts = (): ReferenceTagProse["parts"] => [
	translate("referenceTag.specimens.prose.before"),
	translate("referenceTag.specimens.prose.middle"),
	translate("referenceTag.specimens.prose.and"),
	translate("referenceTag.specimens.prose.after"),
];

/**
 * The title (#835) in each case: one that is cut at the max width, one that fits, none (the hub doesn't know it), one
 * withheld because it held a secret (the title the item has is never drawn), and a long repo with a long title (the
 * title is cut before the repo).
 */
function titleGroups(): ReferenceTagSampleGroup[] {
	const open = { state: "open" } as const;
	const failing = { ...open, ci: ciResults[1] ?? null };
	const groups: readonly (readonly [string, TranslationKey, readonly ReferenceTagSample[]])[] = [
		[
			"long",
			"referenceTag.specimens.titles.long",
			[
				titled("pull", 2001, "long", failing),
				titled("issue", 2002, "long", statusFields("started")),
				titled("linear", 1301, "long", statusFields("started")),
			],
		],
		[
			"short",
			"referenceTag.specimens.titles.short",
			[
				sample("pull", 2011, {
					...failing,
					title: translate("referenceTag.specimens.title.short"),
				}),
				titled("issue", 2012, "fits", statusFields("completed")),
				titled("linear", 1302, "fits", statusFields("completed")),
			],
		],
		[
			"none",
			"referenceTag.specimens.titles.none",
			[
				sample("pull", 2021, failing),
				sample("issue", 2022, statusFields("started")),
				sample("linear", 1303, statusFields("started")),
			],
		],
		[
			"withheld",
			"referenceTag.specimens.titles.withheld",
			[
				titled("pull", 2031, "fits", { ...failing, withheld: ["title"] }),
				titled("issue", 2032, "fits", { ...statusFields("started"), withheld: ["title"] }),
			],
		],
		[
			"long-repo",
			"referenceTag.specimens.titles.longRepo",
			[titled("pull", 2041, "long", { ...failing, repo: "acme/web-app-with-a-long-name" })],
		],
	];
	return groups.map(([key, label, samples]) => ({
		key: `title-${key}`,
		label: translate(label),
		samples,
	}));
}

/** A commit's tag (#850) in each case: no title yet, a short one, one that is cut, one withheld, a long repo. */
function commitGroups(): ReferenceTagSampleGroup[] {
	const groups: readonly (readonly [string, TranslationKey, readonly ReferenceTagSample[]])[] = [
		["none", "referenceTag.specimens.commits.none", [sample("commit", 0x4e1c9d2, {})]],
		[
			"short",
			"referenceTag.specimens.commits.short",
			[sample("commit", 0x4e1c9d3, { title: translate("referenceTag.specimens.title.short") })],
		],
		["long", "referenceTag.specimens.commits.long", [titled("commit", 0x4e1c9d4, "long")]],
		[
			"withheld",
			"referenceTag.specimens.commits.withheld",
			[titled("commit", 0x4e1c9d5, "fits", { withheld: ["title"] })],
		],
		[
			"long-repo",
			"referenceTag.specimens.commits.longRepo",
			[titled("commit", 0x4e1c9d6, "long", { repo: "acme/web-app-with-a-long-name" })],
		],
	];
	return groups.map(([key, label, samples]) => ({
		key: `commit-${key}`,
		label: translate(label),
		samples,
	}));
}

/**
 * The reference tag's specimens (#729): every pull request state with every CI result (split), a GitHub issue's states
 * and statuses and a Linear issue's statuses (rail, #761), tags whose state is unknown, a pull request of a repo whose
 * name doesn't fit (#754), and a sentence with one of each kind in it. Then the title (#835), in every case.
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
	const diffGroups = titleGroups();
	const commitSamples = commitGroups();
	return {
		description: translate("referenceTag.specimens.description"),
		groups,
		prose: {
			parts: proseParts(),
			tags: [
				sample("pull", 900, { state: "merged", ci: ciResults[0] ?? null }),
				sample("linear", 1240, statusFields("started")),
				sample("issue", 640, { state: "open" }),
			],
		},
		diffAction: {
			description: translate("referenceTag.specimens.diff.description"),
			// The first pull request of the first group is the one whose read is on its way.
			pendingKey: diffGroups[0]?.samples[0]?.reference.key ?? "",
			groups: diffGroups,
			prose: {
				parts: proseParts(),
				tags: [
					titled("pull", 2901, "fits", { state: "merged", ci: ciResults[0] ?? null }),
					titled("linear", 1340, "fits", statusFields("started")),
					titled("pull", 2902, "fits", { state: "open", ci: ciResults[2] ?? null }),
				],
			},
		},
		commits: {
			description: translate("referenceTag.specimens.commits.description"),
			// The first commit is the one whose read is on its way.
			pendingKey: commitSamples[0]?.samples[0]?.reference.key ?? "",
			groups: commitSamples,
			prose: {
				parts: proseParts(),
				tags: [
					titled("commit", 0x4e1c9e0, "fits"),
					titled("pull", 2903, "fits", { state: "open", ci: ciResults[0] ?? null }),
					sample("commit", 0x4e1c9e1, {}),
				],
			},
		},
		titles: {
			description: translate("referenceTag.specimens.titles.description"),
			groups: titleGroups(),
			prose: {
				parts: proseParts(),
				tags: [
					titled("pull", 2901, "long", { state: "merged", ci: ciResults[0] ?? null }),
					titled("linear", 1340, "fits", statusFields("started")),
					titled("issue", 2640, "long", { state: "open" }),
				],
			},
		},
	};
}
