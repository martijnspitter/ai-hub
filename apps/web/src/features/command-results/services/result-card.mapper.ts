import { formatDateTime } from "@/core/i18n/format";
import { translate } from "@/core/i18n/translate";
import { referenceTag } from "@/features/references";
import { isWebLink } from "@/shared/lib/guards";
import {
	linearReference,
	type Reference,
	referenceFromUrl,
	splitReferences,
} from "@/shared/lib/references";
import type { BadgeTone } from "@/shared/ui/badge";
import type {
	CommandResultViewModel,
	DiffRow,
	FindingSeverity,
	ResultCardData,
	ResultCardViewModel,
	ResultElement,
	ResultElementData,
	ResultFinding,
	ResultFrameViewModel,
	ResultLayout,
	ResultReference,
	ResultReferenceData,
	ResultRun,
	ResultSection,
	ResultState,
} from "../types/command-result.types";
import { diffCounts, toDiffRows, withFindings } from "./diff-rows.mapper";
import { fence, findingMarkdown, hunkMarkdown, toResultMarkdown } from "./result-markdown.mapper";

export const stateTones: Record<ResultState, BadgeTone> = {
	queued: "neutral",
	running: "accent",
	done: "success",
	failed: "danger",
	superseded: "neutral",
};

export const severityTones: Record<FindingSeverity, BadgeTone> = {
	high: "danger",
	medium: "warning",
	low: "neutral",
};

/** What the frame offers in each state: a running or queued run nothing yet, a failed one Run again. */
function frameActions(state: ResultState, answered: boolean): ResultFrameViewModel["actions"] {
	const runAgain = { key: "runAgain", label: translate("commandResult.action.runAgain") } as const;
	const copy = { key: "copy", label: translate("commandResult.action.copy") } as const;
	switch (state) {
		case "queued":
		case "running":
			return answered ? [copy] : [];
		case "done":
			return [copy, runAgain];
		case "failed":
			return answered ? [copy, runAgain] : [runAgain];
		case "superseded":
			return answered ? [copy] : [];
	}
}

/** A pull request or issue as a reference tag: its link from the URL (or the label), its state as resolved when it ran. */
function toResultReference(
	data: Pick<ResultReferenceData, "kind" | "label" | "state"> & {
		url?: string | undefined;
		title?: string | undefined;
	},
	key: string,
): ResultReference | null {
	const linear = data.url?.includes("linear.app") === true;
	const reference: Reference | null = data.url
		? linear
			? linearReference(data.url, `linear:${data.label}`)
			: referenceFromUrl(data.url)
		: onlyReference(data.label);
	if (!reference) {
		return null;
	}
	const tag = referenceTag({
		kind: data.kind,
		repo: reference.repo,
		number: Number(reference.id),
		state: data.state,
		provider: linear ? "linear" : "github",
		status: null,
		stateType: null,
		ci: null,
		title: data.title ?? null,
	});
	return { key, reference, tag };
}

/** The reference a short form is (`acme/web-app#812`, a URL), or null when the text is anything else. */
function onlyReference(text: string): Reference | null {
	const segments = splitReferences(text.trim());
	const only = segments[0];
	return segments.length === 1 && only?.kind === "reference" ? only.reference : null;
}

function toFinding(f: Extract<ResultElementData, { kind: "finding" }>, key: string): ResultFinding {
	return {
		key,
		severity: f.severity,
		severityLabel: translate(`commandResult.severity.${f.severity}`),
		severityTone: severityTones[f.severity],
		location: `${f.path}:${f.line}`,
		path: f.path,
		line: f.line,
		title: f.title,
		note: f.note,
		excerpt: f.excerpt ? fence(f.excerpt.language ?? "", f.excerpt.code) : null,
		quote: findingMarkdown(f),
	};
}

/** A file's hunks as rows, numbered per hunk; each hunk's header row carries the hunk to quote. */
function diffRows(path: string, hunks: readonly string[]): DiffRow[] {
	return hunks.flatMap((hunk, h) =>
		toDiffRows(hunk).map((row) => ({
			...row,
			key: `${h}-${row.key}`,
			quote: row.kind === "hunk" ? hunkMarkdown(path, hunk) : null,
		})),
	);
}

function toElement(
	e: ResultElementData,
	key: string,
	findings: readonly ResultFinding[],
): ResultElement {
	switch (e.kind) {
		case "text":
			return { kind: "text", key, body: e.body };
		case "list":
			return {
				kind: "list",
				key,
				rows: e.rows.map((r, i) => {
					const reference = r.reference
						? toResultReference(
								{
									kind: "either",
									label: r.reference,
									state: r.state ?? "unknown",
									url: r.reference.startsWith("http") ? r.reference : undefined,
								},
								`${key}-${i}`,
							)
						: null;
					const unlinked = r.reference && !reference ? r.reference : null;
					const note = [unlinked, r.state].filter(Boolean).join(" · ");
					return { key: `${i}`, text: r.text, reference, note: note === "" ? null : note };
				}),
			};
		case "diagram":
			return {
				kind: "diagram",
				key,
				caption: e.caption,
				body: fence(e.language ?? "mermaid", e.source),
			};
		case "code":
			return {
				kind: "code",
				key,
				location: `${e.path}:${e.start_line ?? 1}`,
				body: fence(e.language ?? "", e.code),
			};
		case "diff": {
			const rows = withFindings(diffRows(e.path, e.hunks), e.path, findings);
			const { added, removed } = diffCounts(rows);
			return {
				kind: "diff",
				key,
				diff: { key, path: e.path, counts: `+${added} −${removed}`, rows },
			};
		}
		case "finding":
			return {
				kind: "finding",
				key,
				finding: findings.find((f) => f.key === key) ?? toFinding(e, key),
			};
		case "facts":
			return {
				kind: "facts",
				key,
				title: e.title ?? null,
				facts: e.rows.map((r) => ({
					label: r.label,
					value: r.value,
					link: r.link && isWebLink(r.link) ? r.link : null,
				})),
			};
	}
}

/** "3" beside a section's title: its list rows or findings; "" for anything else. */
function countOf(elements: readonly ResultElement[]): string {
	const n = elements.reduce(
		(sum, e) => sum + (e.kind === "list" ? e.rows.length : e.kind === "finding" ? 1 : 0),
		0,
	);
	return n === 0 ? "" : `${n}`;
}

/** Sections as declared, with nothing in them yet: what the frame shows while the agent works. */
function waitingSections(sections: readonly { id: string; title: string }[]): ResultSection[] {
	return sections.map((s) => ({
		id: s.id,
		title: s.title,
		count: "",
		elements: [],
		empty: translate("commandResult.empty.waiting"),
	}));
}

/**
 * The declared layout (`[commands.output] layout`): side by side, tabs, or stacked. On a phone, and for a layout a newer hub
 * adds, the sections stack (ADR-0038 amendment 2, UX flow 2).
 */
function layoutOf(kind: string, sections: readonly ResultSection[], narrow: boolean): ResultLayout {
	if (narrow || (kind !== "columns" && kind !== "tabs")) {
		return { kind: "sections", sections };
	}
	if (kind === "columns") {
		return { kind, sections };
	}
	return {
		kind,
		sections,
		tabs: sections.map((s) => ({ id: s.id, label: s.count ? `${s.title} ${s.count}` : s.title })),
		defaultTab: sections[0]?.id ?? "",
	};
}

function frameOf(
	fields: Omit<ResultFrameViewModel, "stateLabel" | "stateTone" | "actions">,
	answered: boolean,
): ResultFrameViewModel {
	return {
		...fields,
		stateLabel: translate(`commandResult.state.${fields.state}`),
		stateTone: stateTones[fields.state],
		actions: frameActions(fields.state, answered),
	};
}

/** The frame's state: the invocation's, or superseded once a newer run of the same command and arguments exists. */
function stateOf(frameState: string, superseded: boolean): ResultState {
	if (superseded) {
		return "superseded";
	}
	return frameState === "running" || frameState === "failed" ? frameState : "done";
}

/** Which run a card answers (its invocation, command and arguments). */
export function resultRunOf(data: ResultCardData): ResultRun {
	const f = data.frame;
	return {
		invocationId: f.invocation_id,
		extensionId: f.extension_id,
		commandId: f.command_id,
		args: f.args ?? {},
	};
}

/**
 * A message's `command_result@1` card (checked by `parseResultCard`) as the result card: the hub's frame, the agent's
 * headline, outcome and sections, drawn in the declared layout. `superseded`: a newer run of the same command and arguments
 * is in the thread. `narrow`: a phone, where the sections stack.
 */
export function toResultCard(
	data: ResultCardData,
	key: string,
	options: { readonly superseded: boolean; readonly narrow: boolean },
): ResultCardViewModel {
	const f = data.frame;
	const state = stateOf(f.state, options.superseded);
	const all = data.sections.flatMap((s, si) =>
		s.elements.flatMap((e, ei) => (e.kind === "finding" ? [toFinding(e, `${si}-${ei}`)] : [])),
	);
	const sections: ResultSection[] = data.sections.map((s, si) => {
		const elements = s.elements.map((e, ei) => toElement(e, `${si}-${ei}`, all));
		return {
			id: s.id,
			title: s.title,
			count: countOf(elements),
			elements,
			empty: translate(
				f.state === "running" ? "commandResult.empty.waiting" : "commandResult.empty.nothing",
			),
		};
	});
	const people = { person: f.invoker.display_name, agent: f.agent.display_name };
	const result: CommandResultViewModel = {
		key,
		frame: frameOf(
			{
				command: `/${f.command_id}`,
				title: f.command_title,
				version: f.extension_version
					? translate("commandResult.version", {
							extension: f.extension_id,
							version: f.extension_version,
						})
					: null,
				subjects: (f.references ?? []).flatMap((r, i) => toResultReference(r, `${i}`) ?? []),
				meta: translate("commandResult.meta.at", {
					meta: translate(
						f.state === "running" ? "commandResult.meta.working" : "commandResult.meta.answered",
						people,
					),
					time: formatDateTime(f.answered_at),
				}),
				state,
				outcome: data.outcome ? { label: data.outcome, tone: "accent" } : null,
				headline: data.headline,
				reason: f.state === "failed" ? (f.reason ?? null) : null,
			},
			true,
		),
		sections,
	};
	return {
		run: resultRunOf(data),
		result,
		layout: layoutOf(f.layout, sections, options.narrow),
		markdown: toResultMarkdown(data, options.superseded),
	};
}

/** An invocation without its result yet, as the frame shows it: what ran, for whom, where it is, its sections empty. */
interface PendingRun {
	readonly invocationId: string;
	readonly commandId: string;
	readonly commandTitle: string;
	readonly state: "queued" | "running" | "failed";
	/** "Asked by you · your agent", or "Waiting for your agent's runner". */
	readonly meta: string;
	readonly reason: string;
	readonly references: readonly (Pick<ResultReferenceData, "kind" | "label" | "state"> & {
		url?: string;
		title?: string;
	})[];
	readonly sections: readonly { readonly id: string; readonly title: string }[];
}

/**
 * The frame of a run whose command declares an output and that has no result yet (ADR-0038 amendment 2, point 5): queued
 * or running with its declared sections empty, or failed with its reason and Run again (no sections).
 */
export function toPendingResult(run: PendingRun): CommandResultViewModel {
	return {
		key: run.invocationId,
		frame: frameOf(
			{
				command: `/${run.commandId}`,
				title: run.commandTitle,
				version: null,
				subjects: run.references.flatMap((r, i) => toResultReference(r, `${i}`) ?? []),
				meta: run.meta,
				state: run.state,
				outcome: null,
				headline: null,
				reason: run.state === "failed" && run.reason !== "" ? run.reason : null,
			},
			false,
		),
		sections: run.state === "failed" ? [] : waitingSections(run.sections),
	};
}
