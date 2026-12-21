import type { components } from "@/shared/api/schema.gen";
import { isRecord } from "@/shared/lib/guards";
import type { DiffHunk } from "../types/diff-code.types";
import type {
	DiffCollapseReason,
	DiffDocument,
	DiffFile,
	DiffFileStatus,
	DiffSourceKind,
} from "../types/diff-document.types";

// The hub's words for a diff (`DiffContentV1`, `DiffCardV1`) and the app's: the one place that reads them, for the
// content and for the card.

type Wire = components["schemas"]["DiffContentV1"];
type WireFile = components["schemas"]["DiffFile"];
type WireHunk = components["schemas"]["DiffHunk"];

const statuses: Readonly<Record<string, DiffFileStatus>> = {
	A: "added",
	M: "modified",
	D: "deleted",
	R: "renamed",
};
const reasons: Readonly<Record<string, DiffCollapseReason>> = {
	generated: "generated",
	lock: "lock",
	binary: "binary",
	large: "large",
	excluded: "excluded",
	withheld: "withheld",
};
const sources: Readonly<Record<string, DiffSourceKind>> = {
	worktree: "worktree",
	commit: "commit",
	pr: "pr",
	range: "range",
	compare: "compare",
};

/** A file's status from its letter; null for one this app can't draw (the set is closed: A, M, D, R). */
export const fileStatusOf = (letter: unknown): DiffFileStatus | null =>
	(typeof letter === "string" ? statuses[letter] : undefined) ?? null;

/** Why a file is collapsed; `other` for a reason a newer hub adds (the spec says to tolerate them). */
export const collapseReasonOf = (reason: unknown): DiffCollapseReason =>
	(typeof reason === "string" ? reasons[reason] : undefined) ?? "other";

/** Where a diff came from; `other` for a kind a newer hub adds. */
export const sourceKindOf = (kind: unknown): DiffSourceKind =>
	(typeof kind === "string" ? sources[kind] : undefined) ?? "other";

/** A link the hub gave to GitHub: only an `https://` URL is kept, whatever the document says. */
function httpsUrlOf(value: unknown): string | null {
	if (typeof value !== "string") {
		return null;
	}
	try {
		return new URL(value).protocol === "https:" ? value : null;
	} catch {
		return null;
	}
}

const toHunk = (hunk: WireHunk): DiffHunk => ({
	oldStart: hunk.old_start,
	oldLines: hunk.old_lines,
	newStart: hunk.new_start,
	newLines: hunk.new_lines,
	header: hunk.header ?? "",
	lines: hunk.lines.map((line) => ({
		kind: line.t,
		oldNumber: line.o ?? null,
		newNumber: line.n ?? null,
		text: line.s,
	})),
});

function toFile(file: WireFile): DiffFile | null {
	const status = fileStatusOf(file.status);
	if (!status) {
		return null;
	}
	return {
		path: file.path,
		oldPath: file.old_path ?? null,
		status,
		additions: file.additions,
		deletions: file.deletions,
		collapsed: file.collapsed
			? {
					reason: collapseReasonOf(file.collapsed.reason),
					lines: file.collapsed.lines ?? null,
					// Never a link for a withheld file: the spec says there is none, and none is shown.
					url: file.collapsed.reason === "withheld" ? null : httpsUrlOf(file.collapsed.url),
				}
			: null,
		hunks: file.hunks.map(toHunk),
	};
}

function toOmitted(omitted: Wire["omitted"]): DiffDocument["omitted"] {
	const url = httpsUrlOf(omitted?.url);
	return omitted && url && omitted.files > 0 ? { files: omitted.files, url } : null;
}

/**
 * The content of an artifact of kind `diff` (`get_artifact_content`, `DiffContentV1`) as the app keeps it, or null when
 * it isn't one: not JSON of version 1, or a file status this app can't draw. The hub validated it when it was posted; a
 * kind of source or a reason it doesn't know (the spec says to tolerate them) is drawn as `other`.
 */
export function toDiffDocument(raw: unknown): DiffDocument | null {
	if (!isRecord(raw) || raw.version !== 1 || !isRecord(raw.source) || !Array.isArray(raw.files)) {
		return null;
	}
	const wire = raw as unknown as Wire;
	const files = wire.files.map(toFile);
	if (files.includes(null)) {
		return null;
	}
	return {
		title: wire.title ?? "",
		source: {
			kind: sourceKindOf(wire.source.kind),
			repo: wire.source.repo ?? "",
			worktree: wire.source.worktree ?? null,
			pr: wire.source.pr ?? null,
		},
		base: { ref: wire.base.ref ?? "", sha: wire.base.sha ?? null },
		head: { ref: wire.head.ref ?? "", sha: wire.head.sha ?? null, dirty: wire.head.dirty === true },
		stats: wire.stats,
		files: files as DiffFile[],
		omitted: toOmitted(wire.omitted),
	};
}
