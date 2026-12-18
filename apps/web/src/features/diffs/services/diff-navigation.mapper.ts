import type { DiffSearch } from "@/shared/lib/panel";
import type { DiffViewModel } from "../types/diff.types";
import { type DiffLinkContext, diffHref, diffModeHref } from "./diff-links.mapper";
import type { DiffPartition } from "./diff-view.mapper";

interface HunkPlace {
	readonly path: string;
	readonly index: number;
}

/** Every hunk that is drawn, in stream order (a viewed file is folded and has none on screen). */
function hunkPlaces(
	partition: DiffPartition,
	viewed: readonly string[],
): readonly (HunkPlace & { file: number })[] {
	return partition.stream.flatMap((file, fileIndex) =>
		viewed.includes(file.path)
			? []
			: file.hunks.map((_, index) => ({ path: file.path, index, file: fileIndex })),
	);
}

/**
 * The hunk `n` and `p` lead to. With a hunk in the URL: the one after or before it. Without: the first of the file the
 * view is on (or the first of a later file, when that file has none), and for `p` the last one before that file.
 */
export function adjacentHunk(
	partition: DiffPartition,
	viewed: readonly string[],
	current: string | null,
	search: DiffSearch,
	direction: 1 | -1,
): HunkPlace | null {
	const places = hunkPlaces(partition, viewed);
	const here =
		search.file !== undefined && search.hunk !== undefined
			? places.findIndex((place) => place.path === search.file && place.index === search.hunk)
			: -1;
	if (here >= 0) {
		return places[here + direction] ?? null;
	}
	const at = partition.stream.findIndex((file) => file.path === current);
	if (direction === 1) {
		return places.find((place) => place.file >= Math.max(at, 0)) ?? null;
	}
	return places.findLast((place) => place.file < Math.max(at, 0)) ?? null;
}

/** The file `j` and `k` lead to: the next or previous of the tree's order (the stream, then the collapsed). */
export function adjacentFile(
	partition: DiffPartition,
	current: string | null,
	direction: 1 | -1,
): string | null {
	const paths = [...partition.stream, ...partition.collapsed].map((file) => file.path);
	const at = paths.indexOf(current ?? "");
	return paths[at + direction] ?? null;
}

/**
 * What the keys of a diff on screen need, as strings (the context `diff`): the links `j` `k` `n` `p` lead to, the file
 * `x` marks and `e` shows, and, when `?mode=` rules the mode, the link that toggles it. A missing one is absent.
 */
export function toDiffActionData(input: {
	readonly diffId: string;
	readonly viewModel: DiffViewModel;
	readonly partition: DiffPartition;
	readonly viewed: readonly string[];
	readonly links: DiffLinkContext;
	readonly search: DiffSearch;
}): Record<string, string> {
	const { viewModel, partition, links, search } = input;
	const data: Record<string, string> = { diffId: input.diffId };
	const set = (key: string, value: string | null | undefined) => {
		if (value) {
			data[key] = value;
		}
	};
	const next = adjacentFile(partition, viewModel.current, 1);
	const previous = adjacentFile(partition, viewModel.current, -1);
	set("nextFileHref", next && diffHref(links, { file: next }));
	set("previousFileHref", previous && diffHref(links, { file: previous }));
	const nextHunk = adjacentHunk(partition, input.viewed, viewModel.current, search, 1);
	const previousHunk = adjacentHunk(partition, input.viewed, viewModel.current, search, -1);
	set("nextHunkHref", nextHunk && diffHref(links, { file: nextHunk.path, hunk: nextHunk.index }));
	set(
		"previousHunkHref",
		previousHunk && diffHref(links, { file: previousHunk.path, hunk: previousHunk.index }),
	);
	set("viewedPath", viewModel.current);
	const collapsed = viewModel.collapsedFiles.find((file) => file.path === viewModel.current);
	set("showPath", collapsed?.note?.canShow ? collapsed.path : null);
	set("fullWidthHref", viewModel.fullWidthHref);
	set("closeHref", viewModel.closeHref ?? viewModel.threadHref);
	if (viewModel.canSplit) {
		data.canSplit = "true";
		if (search.mode !== undefined) {
			set(
				"modeHref",
				diffModeHref(
					links,
					{ ...(search.file ? { file: search.file } : {}) },
					search.mode === "split" ? "unified" : "split",
				),
			);
		}
	}
	return data;
}
