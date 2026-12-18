import { translate } from "@/core/i18n/translate";
import { type DiffCardViewModel, toDiffCardData, toDiffCardViewModel } from "@/features/diff-card";
import { type DiffRecord, type DiffViewModel, toDiffViewModel } from "@/features/diffs";
import { fixtureDiffs, toDiffDocument } from "@/features/diffs-standin";

/** One specimen: what it shows, its frame (a CSS width and height) and the view model of the surface it is drawn on. */
interface DiffSpecimen {
	readonly key: "tree" | "panel" | "collapsed" | "phone";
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
	const fixture = fixtureDiffs.find(({ wire }) => wire.id === id);
	const document = fixture ? toDiffDocument(fixture.wire) : null;
	if (!fixture || !document) {
		throw new Error(`diffs-specimens: no fixture ${id}`);
	}
	return {
		document,
		versions: fixture.versions,
		author: { id: "usr_fixture_agent", displayName: "Anna's agent" },
		createdAt: "2026-12-18T10:41:00.000Z",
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
		shown?: readonly string[];
		narrow?: boolean;
		mode?: "unified" | "split";
	} = {},
): DiffViewModel {
	return toDiffViewModel({
		record,
		failed: false,
		view: { viewed: over.viewed ?? [], shown: over.shown ?? [] },
		links: {
			surface,
			threadId: thread.threadId,
			threadPath: surface === "panel" ? thread.threadPath : "",
			diffId: record.document.id,
			mode: undefined,
		},
		search: over.file ? { file: over.file } : {},
		preferredMode: over.mode ?? "unified",
		narrow: over.narrow ?? false,
	});
}

/** The `diff@1` card of a diff, as the thread carries it: the first files, the counts and the base. */
function cardOf(record: DiffRecord): DiffCardViewModel {
	const { document } = record;
	const card = toDiffCardData({
		id: document.id,
		title: document.title,
		source: { kind: document.source.kind, repo: document.source.repo },
		version_number: record.versions.indexOf(document.id) + 1,
		base: document.base,
		stats: document.stats,
		files: document.files.slice(0, 3).map((file) => ({
			path: file.path,
			status: file.status,
			additions: file.additions,
			deletions: file.deletions,
			...(file.collapsed ? { collapsed: file.collapsed.reason } : {}),
		})),
	});
	if (!card) {
		throw new Error("diffs-specimens: the sample card is not a card");
	}
	return toDiffCardViewModel(card, `${thread.threadPath}?panel=diff%3A${document.id}`);
}

/** The workshop's specimens of the diff view (#443): sample data only, from the stand-in's fixtures. */
export function diffSpecimens(): DiffSpecimens {
	const small = recordOf("art_fixture_small_2");
	const large = recordOf("art_fixture_large");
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
				viewModel: view(collapsedOnly, "page", { shown: ["pnpm-lock.yaml"] }),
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
