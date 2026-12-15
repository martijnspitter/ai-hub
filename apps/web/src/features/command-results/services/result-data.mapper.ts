import { isRecord } from "@/shared/lib/guards";
import type {
	ResultCardData,
	ResultElementData,
	ResultReferenceData,
} from "../types/command-result.types";

const str = (value: unknown): value is string => typeof value === "string";
const optStr = (value: unknown) => value === undefined || str(value);
const optNum = (value: unknown) => value === undefined || typeof value === "number";

function isActor(value: unknown): boolean {
	return isRecord(value) && str(value.display_name) && str(value.handle);
}

function isReference(value: unknown): value is ResultReferenceData {
	return (
		isRecord(value) &&
		str(value.kind) &&
		str(value.label) &&
		str(value.state) &&
		optStr(value.url) &&
		optStr(value.title)
	);
}

function isStringRecord(value: unknown): value is Record<string, string> {
	return isRecord(value) && Object.values(value).every(str);
}

function isRows(value: unknown, row: (r: Record<string, unknown>) => boolean): boolean {
	return Array.isArray(value) && value.every((r) => isRecord(r) && row(r));
}

const isExcerpt = (value: unknown) =>
	value === undefined ||
	(isRecord(value) && str(value.code) && optStr(value.language) && optNum(value.start_line));

/** Each element of the catalog, by kind: whether its data has the shape the spec gives it. */
const elementChecks: Record<string, (e: Record<string, unknown>) => boolean> = {
	text: (e) => str(e.body),
	list: (e) => isRows(e.rows, (r) => str(r.text) && optStr(r.reference) && optStr(r.state)),
	diagram: (e) =>
		str(e.source) &&
		str(e.caption) &&
		(e.language === undefined || e.language === "mermaid" || e.language === "vega-lite"),
	code: (e) => str(e.path) && str(e.code) && optStr(e.language) && optNum(e.start_line),
	diff: (e) => str(e.path) && Array.isArray(e.hunks) && e.hunks.every(str),
	finding: (e) =>
		(e.severity === "high" || e.severity === "medium" || e.severity === "low") &&
		str(e.path) &&
		typeof e.line === "number" &&
		str(e.title) &&
		str(e.note) &&
		isExcerpt(e.excerpt),
	facts: (e) =>
		optStr(e.title) && isRows(e.rows, (r) => str(r.label) && str(r.value) && optStr(r.link)),
};

/** An element the client knows, with the shape the spec gives it; one it doesn't know (a newer hub's) is skipped. */
function isElement(value: unknown): value is ResultElementData {
	if (!isRecord(value) || !str(value.kind)) {
		return false;
	}
	return elementChecks[value.kind]?.(value) ?? false;
}

/**
 * The `command_result@1` card's data (ADR-0038 amendment 2), checked: null when the frame or the sections don't have the
 * spec's shape (the message's body, the headline, stands for it). An element of a kind the client doesn't know, or of a
 * shape it doesn't expect, is left out of its section.
 */
export function parseResultCard(data: unknown): ResultCardData | null {
	if (!isRecord(data) || !isRecord(data.frame) || !str(data.headline)) {
		return null;
	}
	const f = data.frame;
	const frameOk =
		str(f.invocation_id) &&
		str(f.extension_id) &&
		str(f.command_id) &&
		str(f.command_title) &&
		isActor(f.invoker) &&
		isActor(f.agent) &&
		str(f.state) &&
		str(f.layout) &&
		str(f.answered_at) &&
		optStr(f.extension_version) &&
		optStr(f.reason) &&
		(f.args === undefined || isStringRecord(f.args)) &&
		(f.references === undefined ||
			(Array.isArray(f.references) && f.references.every(isReference)));
	if (!frameOk || !optStr(data.outcome) || !Array.isArray(data.sections)) {
		return null;
	}
	const sections: ResultCardData["sections"] = [];
	for (const s of data.sections) {
		if (!isRecord(s) || !str(s.id) || !str(s.title) || !Array.isArray(s.elements)) {
			return null;
		}
		sections.push({ id: s.id, title: s.title, elements: s.elements.filter(isElement) });
	}
	return { ...(data as unknown as ResultCardData), sections };
}
