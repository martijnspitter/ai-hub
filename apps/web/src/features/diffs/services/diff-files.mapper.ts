import { type TranslationKey, translate } from "@/core/i18n/translate";
import { formatBytes } from "@/shared/lib/bytes";
import type {
	DiffCollapseReason,
	DiffFile,
	DiffFileStatus,
	DiffNoteViewModel,
	DiffTreeRowViewModel,
} from "../types/diff.types";

const statusOf: Readonly<Record<DiffFileStatus, { letter: string; label: TranslationKey }>> = {
	added: { letter: "A", label: "diffs.status.added" },
	modified: { letter: "M", label: "diffs.status.modified" },
	deleted: { letter: "D", label: "diffs.status.deleted" },
	renamed: { letter: "R", label: "diffs.status.renamed" },
} as const;

/** `A`, `M`, `D` or `R` and what it says in words. */
export function toStatus(status: DiffFileStatus): { letter: string; label: string } {
	const { letter, label } = statusOf[status];
	return { letter, label: translate(label) };
}

/** Files in the order the tree lists them and the stream draws them: by folder, then name (the way a path sorts). */
export function sortedFiles(files: readonly DiffFile[]): readonly DiffFile[] {
	const parts = (file: DiffFile) => file.path.split("/");
	return [...files].sort((a, b) => {
		const left = parts(a);
		const right = parts(b);
		for (let i = 0; i < Math.min(left.length, right.length); i++) {
			const last = (list: string[]) => i === list.length - 1;
			// A folder comes before a file of the folder above it.
			if (last(left) !== last(right)) {
				return last(left) ? 1 : -1;
			}
			const [x = "", y = ""] = [left[i], right[i]];
			if (x !== y) {
				return x < y ? -1 : 1;
			}
		}
		return left.length - right.length;
	});
}

/** Whether a file is drawn as a note instead of its hunks: collapsed by rule and not asked for (a withheld one never is). */
export function isCollapsed(file: DiffFile, shown: readonly string[]): boolean {
	if (!file.collapsed) {
		return false;
	}
	return (
		file.collapsed.reason === "withheld" || !shown.includes(file.path) || file.hunks.length === 0
	);
}

const reasonText: Readonly<Record<DiffCollapseReason, TranslationKey>> = {
	lockfile: "diffs.collapsed.lockfile",
	generated: "diffs.collapsed.generated",
	binary: "diffs.collapsed.binary",
	large: "diffs.collapsed.large",
	excluded: "diffs.collapsed.excluded",
	withheld: "diffs.collapsed.withheld",
};

/** "Lock file · 800 lines not shown", "Binary file · 4 KB → 5 KB", and whether "Show anyway" has hunks to show. */
export function toNote(file: DiffFile): DiffNoteViewModel | null {
	const collapsed = file.collapsed;
	if (!collapsed) {
		return null;
	}
	const reason = translate(reasonText[collapsed.reason]);
	let detail = "";
	if (collapsed.reason === "binary") {
		const { old, new: now } = file.size ?? { old: null, new: null };
		detail =
			old !== null && now !== null
				? translate("diffs.collapsed.sizes", { before: formatBytes(old), after: formatBytes(now) })
				: "";
	} else if (collapsed.lines !== null && collapsed.reason !== "withheld") {
		detail = translate("diffs.collapsed.lines", { count: String(collapsed.lines) });
	}
	return {
		text: detail === "" ? reason : translate("diffs.collapsed.note", { reason, detail }),
		canShow: file.hunks.length > 0 && collapsed.reason !== "withheld",
	};
}

/** `+411` / `−388`: the counts with their signs (a real minus). Empty for none. */
export function signed(sign: "+" | "−", count: number): string {
	return count > 0 ? `${sign}${count}` : `${sign}0`;
}

/** The folder of a path with its slash (`src/jobs/`), or empty at the top. */
function folderOf(path: string): string {
	const slash = path.lastIndexOf("/");
	return slash < 0 ? "" : path.slice(0, slash + 1);
}

/** A tree of files: a folder row (`src/jobs/`) before its files, in the order given. */
export function toTreeRows(
	files: readonly DiffFile[],
	row: (
		file: DiffFile,
	) => Omit<Extract<DiffTreeRowViewModel, { kind: "file" }>, "kind" | "key" | "name" | "depth">,
): readonly DiffTreeRowViewModel[] {
	const rows: DiffTreeRowViewModel[] = [];
	let folder: string | null = null;
	for (const file of files) {
		const dir = folderOf(file.path);
		if (dir !== folder) {
			folder = dir;
			if (dir !== "") {
				rows.push({ kind: "dir", key: `dir:${dir}`, name: dir, depth: 0 });
			}
		}
		rows.push({
			kind: "file",
			key: file.path,
			name: file.path.slice(dir.length),
			depth: dir === "" ? 0 : 1,
			...row(file),
		});
	}
	return rows;
}
