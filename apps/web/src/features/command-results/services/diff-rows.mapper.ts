import { diffLineKind } from "@/shared/lib/code-languages";
import type { DiffRow, ResultFinding } from "../types/command-result.types";

const hunkHeader = /^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@/;

/**
 * A `diff` element's hunks (unified form, ADR-0038 amendment 2) as rows with their line numbers on the old and the new
 * side, so a finding can sit under its line. Lines before the first hunk header are ignored, and `---`/`+++` headers too.
 */
export function toDiffRows(hunks: string): DiffRow[] {
	const rows: DiffRow[] = [];
	let oldLine = 0;
	let newLine = 0;
	let started = false;
	hunks.split("\n").forEach((text, index) => {
		const header = hunkHeader.exec(text);
		if (header) {
			oldLine = Number(header[1]);
			newLine = Number(header[2]);
			started = true;
			rows.push({
				key: `${index}`,
				kind: "hunk",
				oldLine: null,
				newLine: null,
				text,
				findings: [],
			});
			return;
		}
		if (!started || text.startsWith("+++") || text.startsWith("---")) {
			return;
		}
		const kind = diffLineKind(text);
		const body = text.slice(1);
		if (kind === "added") {
			rows.push({
				key: `${index}`,
				kind,
				oldLine: null,
				newLine: newLine++,
				text: body,
				findings: [],
			});
		} else if (kind === "removed") {
			rows.push({
				key: `${index}`,
				kind,
				oldLine: oldLine++,
				newLine: null,
				text: body,
				findings: [],
			});
		} else {
			rows.push({
				key: `${index}`,
				kind: "context",
				oldLine: oldLine++,
				newLine: newLine++,
				text: body,
				findings: [],
			});
		}
	});
	return rows;
}

/** "+12 −3": the lines a diff adds and removes. */
export function diffCounts(rows: readonly DiffRow[]): { added: number; removed: number } {
	return {
		added: rows.filter((row) => row.kind === "added").length,
		removed: rows.filter((row) => row.kind === "removed").length,
	};
}

/**
 * The rows around some lines on the new side: `context` rows before the first and after the last, without hunk headers.
 * Empty when the diff shows none of them, so a finding never points at lines it isn't about.
 */
export function excerptAround(
	rows: readonly DiffRow[],
	lines: readonly number[],
	context = 3,
): DiffRow[] {
	const body = rows.filter((row) => row.kind !== "hunk");
	const at = body.flatMap((row, index) =>
		row.newLine !== null && lines.includes(row.newLine) ? [index] : [],
	);
	const first = at[0];
	const last = at.at(-1);
	if (first === undefined || last === undefined) {
		return [];
	}
	return body.slice(Math.max(first - context, 0), last + context + 1);
}

/**
 * A file's findings in groups whose excerpts would overlap (lines at most `2 × context` apart), in line order, so
 * findings close together share one excerpt instead of repeating the same lines.
 */
export function nearbyGroups<T extends { readonly line: number }>(
	findings: readonly T[],
	context = 3,
): T[][] {
	const groups: T[][] = [];
	for (const finding of [...findings].sort((a, b) => a.line - b.line)) {
		const group = groups.at(-1);
		const previous = group?.at(-1);
		if (group && previous && finding.line - previous.line <= 2 * context) {
			group.push(finding);
		} else {
			groups.push([finding]);
		}
	}
	return groups;
}

/** The rows with each finding of this file on the line it is about (new side); a removed line gets none. */
export function withFindings(
	rows: readonly DiffRow[],
	path: string,
	findings: readonly ResultFinding[],
): DiffRow[] {
	const ofFile = findings.filter((f) => f.path === path);
	return rows.map((row) => ({
		...row,
		findings: row.newLine === null ? [] : ofFile.filter((f) => f.line === row.newLine),
	}));
}
