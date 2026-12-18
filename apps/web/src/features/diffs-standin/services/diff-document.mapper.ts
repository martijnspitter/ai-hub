import type { DiffHunk, DiffLine } from "@/features/diff-code";
import type {
	DiffCollapseReason,
	DiffDocument,
	DiffFile,
	DiffFileStatus,
	DiffSourceKind,
} from "@/features/diffs";
import { isKeyOf, isRecord } from "@/shared/lib/guards";

const statuses: Readonly<Record<DiffFileStatus, true>> = {
	added: true,
	modified: true,
	deleted: true,
	renamed: true,
};
const reasons: Readonly<Record<DiffCollapseReason, true>> = {
	generated: true,
	lockfile: true,
	binary: true,
	large: true,
	excluded: true,
	withheld: true,
};
const sources: Readonly<Record<DiffSourceKind, true>> = {
	pr: true,
	commit: true,
	worktree: true,
	range: true,
	proposal: true,
};

const text = (value: unknown): string | null => (typeof value === "string" ? value : null);
const count = (value: unknown): number =>
	typeof value === "number" && Number.isFinite(value) && value >= 0 ? value : 0;
const number = (value: unknown): number | null =>
	typeof value === "number" && Number.isFinite(value) ? value : null;

function toLine(raw: unknown): DiffLine | null {
	if (
		!isRecord(raw) ||
		(raw.t !== " " && raw.t !== "+" && raw.t !== "-") ||
		typeof raw.s !== "string"
	) {
		return null;
	}
	return { kind: raw.t, oldNumber: number(raw.o), newNumber: number(raw.n), text: raw.s };
}

function toHunk(raw: unknown): DiffHunk | null {
	if (!isRecord(raw) || !Array.isArray(raw.lines)) {
		return null;
	}
	const lines = raw.lines.map(toLine);
	if (lines.includes(null)) {
		return null;
	}
	return {
		oldStart: count(raw.old_start),
		oldLines: count(raw.old_lines),
		newStart: count(raw.new_start),
		newLines: count(raw.new_lines),
		header: text(raw.header) ?? "",
		lines: lines as DiffLine[],
	};
}

function toFile(raw: unknown): DiffFile | null {
	if (!isRecord(raw) || typeof raw.path !== "string" || !isKeyOf(statuses, raw.status)) {
		return null;
	}
	const hunks = (Array.isArray(raw.hunks) ? raw.hunks : []).map(toHunk);
	if (hunks.includes(null)) {
		return null;
	}
	const collapsed =
		isRecord(raw.collapsed) && isKeyOf(reasons, raw.collapsed.reason) ? raw.collapsed : null;
	const size = isRecord(raw.size) ? raw.size : null;
	return {
		path: raw.path,
		oldPath: text(raw.old_path),
		status: raw.status,
		binary: raw.binary === true,
		language: text(raw.language),
		additions: count(raw.additions),
		deletions: count(raw.deletions),
		collapsed: collapsed
			? { reason: collapsed.reason as DiffCollapseReason, lines: number(collapsed.lines) }
			: null,
		size: size ? { old: number(size.old), new: number(size.new) } : null,
		hunks: hunks as DiffHunk[],
	};
}

/**
 * The content of an artifact of kind `diff` (`get_artifact_content`, `application/vnd.ai-hub.diff+json`, docs/design/
 * diff-view.md §4) as the app keeps it, or null when it isn't one. The server validated it; this is what stops a
 * newer shape from drawing wrongly: an unknown kind of source, file status or line type makes the whole read fail.
 */
export function toDiffDocument(raw: unknown): DiffDocument | null {
	if (
		!isRecord(raw) ||
		raw.type !== "diff" ||
		raw.version !== 1 ||
		typeof raw.id !== "string" ||
		!isRecord(raw.source) ||
		!isKeyOf(sources, raw.source.kind) ||
		!Array.isArray(raw.files)
	) {
		return null;
	}
	const files = raw.files.map(toFile);
	if (files.includes(null)) {
		return null;
	}
	const base = isRecord(raw.base) ? raw.base : {};
	const head = isRecord(raw.head) ? raw.head : {};
	const stats = isRecord(raw.stats) ? raw.stats : {};
	return {
		id: raw.id,
		threadId: text(raw.thread_id) ?? "",
		supersedes: text(raw.supersedes),
		title: text(raw.title) ?? "",
		source: {
			kind: raw.source.kind,
			repo: text(raw.source.repo) ?? "",
			worktree: text(raw.source.worktree),
			pr: number(raw.source.pr),
		},
		base: { ref: text(base.ref) ?? "", sha: text(base.sha) },
		head: { ref: text(head.ref) ?? "", sha: text(head.sha), dirty: head.dirty === true },
		stats: {
			files: count(stats.files),
			additions: count(stats.additions),
			deletions: count(stats.deletions),
			collapsed: count(stats.collapsed),
		},
		files: files as DiffFile[],
	};
}
