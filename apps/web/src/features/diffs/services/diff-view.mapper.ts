import { type TranslationKey, translate } from "@/core/i18n/translate";
import {
	type DiffCommentsViewModel,
	type DiffSelection,
	noComments,
	toHunkSelection,
} from "@/features/anchored-comments";
import type { DiffDocument, DiffFile } from "@/features/diff-code";
import {
	type DiffMode,
	hunkId,
	hunkOfLine,
	hunksHeight,
	isCollapsed,
	signed,
	sortedFiles,
	toHunkViewModel,
	toNewerVersionBanner,
	toNote,
	toOmittedBanner,
	toStatus,
	toTreeRows,
} from "@/features/diff-code";
import { type DiffComparisonViewModel, noComparison } from "@/features/diff-comparisons";
import { languageOfPath } from "@/shared/lib/code-languages";
import type { DiffSearch } from "@/shared/lib/panel";
import { paths } from "@/shared/lib/paths";
import type {
	DiffFileViewModel,
	DiffRecord,
	DiffViewModel,
	DiffViewState,
} from "../types/diff.types";
import { type DiffLinkContext, diffFullWidthHref, diffHref } from "./diff-links.mapper";

/** What the mapper reads: the diff, what the person did to it, where it is drawn and what the URL says. */
export interface DiffViewInput {
	readonly record: DiffRecord | undefined;
	readonly failed: boolean;
	readonly failureCode?: string | undefined;
	readonly view: DiffViewState;
	readonly links: DiffLinkContext;
	readonly search: DiffSearch;
	/** The line or hunk picked to comment on, and the comments (#444); none by default. */
	readonly selection?: DiffSelection | null;
	readonly comments?: DiffCommentsViewModel;
	/** Comparing with an earlier version (#849); none by default. */
	readonly comparison?: DiffComparisonViewModel;
	/** The mode this browser remembers. */
	readonly preferredMode: DiffMode;
	/** A phone: one column of code. */
	readonly narrow: boolean;
}

/** The files drawn in the stream, and those that stand as notes under "Collapsed". */
export interface DiffPartition {
	readonly stream: readonly DiffFile[];
	readonly collapsed: readonly DiffFile[];
}

export function partitionFiles(document: DiffDocument): DiffPartition {
	const files = sortedFiles(document.files);
	return {
		stream: files.filter((file) => !isCollapsed(file)),
		collapsed: files.filter(isCollapsed),
	};
}

/** The mode to draw: split needs the page's width, so the panel and a phone draw unified (and say so). */
export function effectiveMode(
	requested: DiffMode,
	links: Pick<DiffLinkContext, "surface">,
	narrow: boolean,
): { mode: DiffMode; note: string; canSplit: boolean } {
	const canSplit = links.surface === "page" && !narrow;
	if (requested === "split" && !canSplit) {
		return {
			mode: "unified",
			canSplit,
			note: translate(narrow ? "diffs.mode.noRoomNarrow" : "diffs.mode.noRoomPanel"),
		};
	}
	return { mode: requested, note: "", canSplit };
}

const sourceText: Readonly<Record<DiffDocument["source"]["kind"], TranslationKey>> = {
	pr: "diffs.source.pr",
	commit: "diffs.source.commit",
	worktree: "diffs.source.worktree",
	range: "diffs.source.range",
	compare: "diffs.source.compare",
	other: "diffs.source.other",
};

const shortSha = (sha: string | null) => (sha ? sha.slice(0, 7) : "");

/** "main@4e1c9d2 → agent/export-retry (uncommitted)". */
function rangeText(document: DiffDocument): string {
	const base = document.base.sha
		? `${document.base.ref}@${shortSha(document.base.sha)}`
		: document.base.ref;
	const head = document.head.sha
		? `${document.head.ref}@${shortSha(document.head.sha)}`
		: document.head.ref;
	return `${base} → ${head}${document.head.dirty ? ` ${translate("diffs.uncommitted")}` : ""}`;
}

/** The file the view is on: the one the URL names, else the first of the stream, else the first collapsed. */
export function currentPath(partition: DiffPartition, file: string | undefined): string | null {
	const all = [...partition.stream, ...partition.collapsed];
	return all.find((candidate) => candidate.path === file)?.path ?? all[0]?.path ?? null;
}

/** How many files around the current one (and at the top) are drawn at once, before the stream windows the rest. */
const eagerFiles = 2;

function toFileViewModel(
	file: DiffFile,
	input: {
		readonly index: number;
		readonly current: string | null;
		readonly scrollTo: boolean;
		readonly currentIndex: number;
		readonly view: DiffViewState;
		readonly mode: DiffMode;
		readonly hunk: number | undefined;
		readonly links: DiffLinkContext;
		readonly note: boolean;
		readonly selection: DiffSelection | null;
	},
): DiffFileViewModel {
	const { view, mode } = input;
	const viewed = view.viewed.includes(file.path);
	const current = file.path === input.current;
	const slash = file.path.lastIndexOf("/");
	const shownHunks = !input.note && !viewed;
	return {
		key: file.path,
		path: file.path,
		title: file.path.slice(slash + 1),
		status: toStatus(file.status),
		renamedFrom: file.oldPath ? translate("diffs.renamedFrom", { path: file.oldPath }) : "",
		additions: signed("+", file.additions),
		deletions: signed("−", file.deletions),
		current,
		scrollTo: input.scrollTo && current,
		viewed,
		viewedLabel: translate(viewed ? "diffs.viewed.unmark" : "diffs.viewed.mark", {
			path: file.path,
		}),
		language: languageOfPath(file.path),
		note: input.note ? toNote(file) : null,
		hunks: shownHunks
			? file.hunks.map((hunk, index) =>
					toHunkViewModel(
						hunk,
						`${file.path}#${index}`,
						mode,
						current && input.hunk === index,
						toHunkSelection(input.selection, file.path, hunkId(hunk)),
					),
				)
			: [],
		height: shownHunks ? hunksHeight(file.hunks, mode) : 0,
		eager: input.index < eagerFiles || Math.abs(input.index - input.currentIndex) <= 1,
		href: diffHref(input.links, { file: file.path }),
	};
}

/** The version switcher: the diff's chain, or (while a comparison is open) the chain of the version it is up to (#849). */
function toVersions(
	record: DiffRecord,
	links: DiffLinkContext,
	comparison: DiffComparisonViewModel,
) {
	if (comparison.chain) {
		return comparison.chain;
	}
	const position = record.versions.indexOf(record.id) + 1;
	const count = record.versions.length;
	return {
		versionLabel:
			count > 1
				? translate("diffs.versionOf", { number: String(position), count: String(count) })
				: translate("diffs.version", { number: "1" }),
		versions:
			count > 1
				? record.versions.map((id, index) => ({
						id,
						label: translate("diffs.version", { number: String(index + 1) }),
						href: diffHref(links, {}, id),
						current: id === record.id,
					}))
				: [],
		newer: toNewerVersionBanner(record.versions, record.id, (id) => diffHref(links, {}, id)),
	};
}

const failureText: Readonly<Record<string, TranslationKey>> = {
	artifact_not_found: "diffs.failed.notFound",
	artifact_content_missing: "diffs.failed.contentMissing",
	artifact_withdrawn: "diffs.failed.withdrawn",
	artifact_not_a_diff: "diffs.failed.notADiff",
};

const emptyView = {
	title: "",
	repo: "",
	author: "",
	source: "",
	range: "",
	stats: "",
	versionLabel: "",
	versions: [],
	newer: null,
	comparison: noComparison,
	commentable: true,
	viewedLabel: "",
	current: null,
	threadHref: null,
	fullWidthHref: null,
	closeHref: null,
	omitted: null,
	tree: [],
	collapsedTree: [],
	treeTitle: "",
	collapsedTitle: "",
	files: [],
	comments: noComments,
	collapsedFiles: [],
	switcher: [],
} as const;

/** The diff view: the header, the tree, the stream (windowed by file) and the notes of the collapsed files. */
export function toDiffViewModel(input: DiffViewInput): DiffViewModel {
	const { record, links, search } = input;
	const requested = search.mode ?? input.preferredMode;
	const { mode, note: modeNote, canSplit } = effectiveMode(requested, links, input.narrow);
	if (!record) {
		return {
			...emptyView,
			state: input.failed ? "failed" : "loading",
			failure: input.failed
				? translate(failureText[input.failureCode ?? ""] ?? "diffs.failed.other")
				: "",
			mode,
			modeNote,
			canSplit,
			narrow: input.narrow,
		};
	}
	const { document } = record;
	const partition = partitionFiles(document);
	const current = currentPath(partition, search.file);
	const currentIndex = partition.stream.findIndex((file) => file.path === current);
	const hunk =
		search.hunk ??
		hunkOfLine(
			[...partition.stream, ...partition.collapsed].find((file) => file.path === current),
			search.line,
		);
	const draw = (file: DiffFile, index: number, note: boolean) =>
		toFileViewModel(file, {
			index,
			current,
			scrollTo: search.file !== undefined,
			currentIndex,
			view: input.view,
			mode,
			hunk,
			links,
			note,
			selection: input.selection ?? null,
		});
	const treeRow = (file: DiffFile) => ({
		status: toStatus(file.status),
		additions: signed("+", file.additions),
		deletions: signed("−", file.deletions),
		current: file.path === current,
		viewed: input.view.viewed.includes(file.path),
		href: diffHref(links, { file: file.path }),
	});
	const comparison = input.comparison ?? noComparison;
	const total = document.files.length;
	const panel = links.surface === "panel";
	const fileSearch = current === null ? {} : { file: current };
	const withNote = (file: DiffFile) => draw(file, -1, true);
	return {
		state: "ready",
		failure: "",
		title: document.title,
		repo: document.source.pr
			? `${document.source.repo}#${document.source.pr}`
			: document.source.repo,
		author: translate("diffs.postedBy", { name: record.author }),
		source: translate(sourceText[document.source.kind]),
		range: rangeText(document),
		stats: translate("diffs.stats", {
			files: String(document.stats.files),
			additions: String(document.stats.additions),
			deletions: String(document.stats.deletions),
		}),
		...toVersions(record, links, comparison),
		comparison,
		commentable: comparison.header === null,
		omitted: toOmittedBanner(document.omitted),
		viewedLabel: translate("diffs.viewed.count", {
			done: String(
				input.view.viewed.filter((path) => document.files.some((file) => file.path === path))
					.length,
			),
			total: String(total),
		}),
		mode,
		modeNote,
		canSplit,
		narrow: input.narrow,
		current,
		threadHref: panel ? null : paths.thread(links.threadId),
		fullWidthHref: panel ? diffFullWidthHref(links, fileSearch) : null,
		closeHref: panel ? links.threadPath : null,
		treeTitle: translate("diffs.tree.files", { count: String(partition.stream.length) }),
		collapsedTitle: translate("diffs.tree.collapsed", {
			count: String(partition.collapsed.length),
		}),
		tree: toTreeRows(partition.stream, treeRow),
		collapsedTree: toTreeRows(partition.collapsed, treeRow),
		files: partition.stream.map((file, index) => draw(file, index, false)),
		comments: input.comments ?? noComments,
		collapsedFiles: partition.collapsed.map(withNote),
		switcher: [
			...partition.stream.map((file) => ({
				key: file.path,
				label: file.path.slice(file.path.lastIndexOf("/") + 1),
				href: diffHref(links, { file: file.path }),
				current: file.path === current,
			})),
			...(partition.collapsed.length > 0 && partition.collapsed[0]
				? [
						{
							key: "collapsed",
							label: translate("diffs.switcher.collapsed", {
								count: String(partition.collapsed.length),
							}),
							href: diffHref(links, { file: partition.collapsed[0].path }),
							current: partition.collapsed.some((file) => file.path === current),
						},
					]
				: []),
		],
	};
}
