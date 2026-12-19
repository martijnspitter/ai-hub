import { translate } from "@/core/i18n/translate";
import { type DiffCardViewModel, toDiffCardData, toDiffCardViewModel } from "@/features/diff-card";
import { toDiffDocument } from "@/features/diff-code";
import { type DiffRecord, type DiffViewModel, toDiffViewModel } from "@/features/diffs";
import { fixtureDiffs } from "../types/diff-fixtures";

/** One specimen: what it shows, its frame (a CSS width and height) and the view model of the surface it is drawn on. */
interface DiffSpecimen {
	readonly key: "tree" | "panel" | "collapsed" | "github" | "phone";
	readonly caption: string;
	readonly surface: "page" | "panel";
	readonly frame: string;
	readonly viewModel: DiffViewModel;
}

export interface DiffSpecimens {
	readonly title: string;
	readonly description: string;
	readonly card: DiffCardViewModel;
	readonly specimens: readonly DiffSpecimen[];
}

function recordOf(id: string): DiffRecord {
	const fixture = fixtureDiffs.find((candidate) => candidate.id === id);
	const document = fixture ? toDiffDocument(fixture.content) : null;
	if (!fixture || !document) {
		throw new Error(`diffs-specimens: no fixture ${id}`);
	}
	return {
		id,
		author: fixture.author === "hub" ? "Hub" : "Anna's agent",
		document,
		versions: fixture.versions,
	};
}

const thread = {
	threadId: "thr_01fixturediffs",
	threadPath: "/channels/dev/threads/thr_01fixturediffs",
};

function view(
	record: DiffRecord,
	surface: "page" | "panel",
	over: {
		file?: string;
		viewed?: readonly string[];
		narrow?: boolean;
		mode?: "unified" | "split";
	} = {},
): DiffViewModel {
	return toDiffViewModel({
		record,
		failed: false,
		view: { viewed: over.viewed ?? [] },
		links: {
			surface,
			threadId: thread.threadId,
			threadPath: surface === "panel" ? thread.threadPath : "",
			diffId: record.id,
			mode: undefined,
		},
		search: over.file ? { file: over.file } : {},
		preferredMode: over.mode ?? "unified",
		narrow: over.narrow ?? false,
	});
}

/** The `diff@1` card of a diff, as the hub writes it: the first files, the counts and the base. */
function cardOf(record: DiffRecord): DiffCardViewModel {
	const { document } = record;
	const letters = { added: "A", modified: "M", deleted: "D", renamed: "R" } as const;
	const card = toDiffCardData({
		artifact_id: record.id,
		title: document.title,
		source: { kind: document.source.kind, repo: document.source.repo },
		base: document.base,
		head: document.head,
		stats: document.stats,
		files: document.files.slice(0, 3).map((file) => ({
			path: file.path,
			status: letters[file.status],
			additions: file.additions,
			deletions: file.deletions,
			...(file.collapsed ? { collapsed: file.collapsed.reason } : {}),
		})),
	});
	if (!card) {
		throw new Error("diffs-specimens: the sample card is not a card");
	}
	return toDiffCardViewModel(card, `${thread.threadPath}?panel=diff%3A${record.id}`);
}

/** The workshop's specimens of the diff view (#443): sample data only, from the fixtures. */
export function diffSpecimens(): DiffSpecimens {
	const small = recordOf("art_fixture_small_2");
	const large = recordOf("art_fixture_large");
	// A pull request fetched from GitHub, on its first version while a push has made the second (#445).
	// Its new file and the collapsed ones: the notes are what this specimen is about, so they sit in view.
	const fetched = recordOf("art_fixture_pr_1");
	const github: DiffRecord = {
		...fetched,
		document: {
			...fetched.document,
			files: fetched.document.files.filter(
				(file) => file.path === "src/jobs/retry.ts" || file.collapsed !== null,
			),
		},
	};
	const collapsedOnly: DiffRecord = {
		...large,
		document: {
			...large.document,
			files: large.document.files.filter((file) => file.collapsed !== null),
		},
	};
	return {
		title: translate("diffs.specimens.title"),
		description: translate("diffs.specimens.description"),
		card: cardOf(small),
		specimens: [
			{
				key: "tree",
				caption: translate("diffs.specimens.tree"),
				surface: "page",
				frame: "h-[40rem] w-full max-w-6xl",
				viewModel: view(small, "page", {
					file: "src/jobs/export-job.ts",
					viewed: ["docs/jobs.md"],
				}),
			},
			{
				key: "panel",
				caption: translate("diffs.specimens.panel"),
				surface: "panel",
				frame: "h-[40rem] w-(--size-diff-panel)",
				viewModel: view(small, "panel"),
			},
			{
				key: "collapsed",
				caption: translate("diffs.specimens.collapsed"),
				surface: "page",
				frame: "h-[34rem] w-full max-w-6xl",
				viewModel: view(collapsedOnly, "page"),
			},
			{
				key: "github",
				caption: translate("diffs.specimens.github"),
				surface: "page",
				frame: "h-[40rem] w-full max-w-6xl",
				viewModel: view(github, "page", { file: "config/prod.ts" }),
			},
			{
				key: "phone",
				caption: translate("diffs.specimens.phone"),
				surface: "page",
				frame: "h-[40rem] w-[390px]",
				viewModel: view(small, "page", { narrow: true }),
			},
		],
	};
}
