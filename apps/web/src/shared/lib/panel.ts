// The side panel is a search parameter, never a route (docs/design/05 §3): `?panel=overview`, `?panel=agent:$agentId`, `?panel=diff:$diffId`. It
// opens on any page and survives a reload. Unknown values are ignored; the old `?panel=thread` is the Overview (#600).

export type Panel =
	| { readonly kind: "overview" }
	| { readonly kind: "agent"; readonly agentId: string }
	| { readonly kind: "diff"; readonly diffId: string };

/** What the Overview was called in the URL before #600; it still opens the Overview. */
const legacyThread = "thread";

/** What a panel is called in the URL. */
export const panelValue = {
	overview: "overview",
	agent: (agentId: string) => `agent:${agentId}`,
	diff: (diffId: string) => `diff:${diffId}`,
} as const;

/** The panel a `?panel=` value names, or null for none or an unknown one. */
export function parsePanel(value: unknown): Panel | null {
	if (typeof value !== "string") {
		return null;
	}
	if (value === "overview" || value === legacyThread) {
		return { kind: "overview" };
	}
	if (value.startsWith("agent:") && value.length > "agent:".length) {
		return { kind: "agent", agentId: value.slice("agent:".length) };
	}
	if (value.startsWith("diff:") && value.length > "diff:".length) {
		return { kind: "diff", diffId: value.slice("diff:".length) };
	}
	return null;
}

/** `?panel=` as the route keeps it: only a value that names a panel (absent stays absent), `thread` as `overview`. */
export function panelSearch(value: unknown): { panel?: string } {
	if (value === legacyThread) {
		return { panel: panelValue.overview };
	}
	return typeof value === "string" && parsePanel(value) !== null ? { panel: value } : {};
}

/** A path with the panel opened (`value`), or without any panel (`null`). Keeps the other search parameters. */
export function withPanel(path: string, value: string | null): string {
	const [base = path, query = ""] = path.split("?", 2);
	const params = new URLSearchParams(query);
	params.delete("panel");
	if (value !== null) {
		params.append("panel", value);
	}
	const text = params.toString();
	return text === "" ? base : `${base}?${text}`;
}

/** Where a diff is read (#443): the file, the hunk of it and the mode in the URL (`?file=`, `?hunk=`, `?mode=`), and a line (#444). */
export interface DiffSearch {
	readonly file?: string;
	/** A line of that file, in the text form of an anchor: `R9` (new side), `L9` (old side) or `@-14,9+14,17` (a hunk). */
	readonly line?: string;
	/** The index of a hunk of that file. */
	readonly hunk?: number;
	readonly mode?: "unified" | "split";
}

const linePattern = /^(?:[LR]\d+|@-\d+,\d+\+\d+,\d+)$/;

/** The diff parameters of a search as the route keeps them: absent stays absent, anything unusable is dropped. */
export function diffSearch(search: Record<string, unknown>): DiffSearch {
	const hunk = typeof search.hunk === "string" ? Number(search.hunk) : search.hunk;
	return {
		...(typeof search.file === "string" && search.file !== "" ? { file: search.file } : {}),
		...(typeof search.line === "string" && linePattern.test(search.line)
			? { line: search.line }
			: {}),
		...(typeof hunk === "number" && Number.isInteger(hunk) && hunk >= 0 ? { hunk } : {}),
		...(search.mode === "unified" || search.mode === "split" ? { mode: search.mode } : {}),
	};
}

/** `path` with the diff parameters set (a missing one is removed); other search parameters stay. */
export function withDiffSearch(path: string, search: DiffSearch): string {
	const [base = path, query = ""] = path.split("?", 2);
	const params = new URLSearchParams(query);
	for (const key of ["file", "line", "hunk", "mode"]) {
		params.delete(key);
	}
	if (search.file !== undefined) {
		params.set("file", search.file);
	}
	if (search.line !== undefined) {
		params.set("line", search.line);
	}
	if (search.hunk !== undefined) {
		params.set("hunk", String(search.hunk));
	}
	if (search.mode !== undefined) {
		params.set("mode", search.mode);
	}
	const text = params.toString();
	return text === "" ? base : `${base}?${text}`;
}
