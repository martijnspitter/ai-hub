import { type TranslationKey, type TranslationParams, translate } from "@/core/i18n/translate";
import { type OverviewReference, referenceTag } from "@/features/references";
import { referenceFromUrl } from "@/shared/lib/references";
import type { BadgeTone } from "@/shared/ui/badge";
import type {
	CommandResultSpecimens,
	CommandResultViewModel,
	FindingExcerpt,
	FindingSeverity,
	ResultDiff,
	ResultElement,
	ResultFinding,
	ResultFrameViewModel,
	ResultLayout,
	ResultListRow,
	ResultReference,
	ResultSection,
	ResultState,
} from "../types/command-result.types";
import {
	diffCounts,
	excerptAround,
	nearbyGroups,
	toDiffRows,
	withFindings,
} from "./diff-rows.mapper";

const stateTones: Record<ResultState, BadgeTone> = {
	queued: "neutral",
	running: "accent",
	done: "success",
	failed: "danger",
	superseded: "neutral",
};

const severityTones: Record<FindingSeverity, BadgeTone> = {
	high: "danger",
	medium: "warning",
	low: "neutral",
};

const base: OverviewReference = {
	kind: "pull_request",
	repo: "acme/web-app",
	number: 0,
	url: "",
	label: "",
	title: null,
	state: "unknown",
	source: null,
	author: null,
	reviewers: [],
	withheld: [],
	linkedBy: null,
	provider: "github",
	status: null,
	assignee: null,
	priority: null,
	ci: null,
};

const passed = { state: "passed", done: 5, total: 5, failed: 0 } as const;

/** A pull request or issue of acme/web-app as the thread's reference tag draws it (#729). */
function referenceOf(
	kind: "pull" | "issue",
	number: number,
	fields: Partial<OverviewReference> = {},
): ResultReference {
	const url = `https://github.com/acme/web-app/${kind === "pull" ? "pull" : "issues"}/${number}`;
	const reference = referenceFromUrl(url);
	if (!reference) {
		throw new Error(`not a reference: ${url}`);
	}
	const item: OverviewReference = {
		...base,
		...fields,
		kind: kind === "pull" ? "pull_request" : "issue",
		number,
		url,
		label: reference.label,
	};
	return { key: `${kind}-${number}`, reference, tag: referenceTag(item) };
}

const t = (key: TranslationKey, params?: TranslationParams) => translate(key, params);

function frame(
	state: ResultState,
	command: "standup" | "review",
	fields: Partial<ResultFrameViewModel> = {},
): ResultFrameViewModel {
	const actions: Record<ResultState, ResultFrameViewModel["actions"]> = {
		queued: [],
		running: [],
		done: [
			{ key: "copy", label: t("commandResult.action.copy") },
			{ key: "again", label: t("commandResult.action.runAgain") },
		],
		failed: [{ key: "again", label: t("commandResult.action.runAgain") }],
		superseded: [{ key: "newer", label: t("commandResult.action.newer") }],
	};
	const params = {
		person: t("commandResult.sample.person"),
		agent: t("commandResult.sample.agent"),
		time: "17:20",
	};
	return {
		command: `/${command}`,
		title: t(`commandResult.sample.${command}.title`),
		subject: command === "review" ? referenceOf("pull", 812, { state: "open", ci: passed }) : null,
		meta:
			state === "done" || state === "superseded"
				? t("commandResult.sample.asked", params)
				: t("commandResult.sample.askedRunning", params),
		state,
		stateLabel: t(`commandResult.state.${state}`),
		stateTone: stateTones[state],
		outcome: null,
		headline: null,
		reason: null,
		actions: actions[state],
		...fields,
	};
}

function section(
	id: string,
	title: TranslationKey,
	elements: readonly ResultElement[],
	count = "",
): ResultSection {
	return { id, title: t(title), count, elements, empty: t("commandResult.empty.nothing") };
}

/** The same sections with nothing in them yet: what the frame shows while the agent works. */
const waiting = (sections: readonly ResultSection[]): ResultSection[] =>
	sections.map((s) => ({ ...s, count: "", elements: [], empty: t("commandResult.empty.waiting") }));

function row(
	key: string,
	text: TranslationKey,
	reference: ResultReference | null = null,
	note: TranslationKey | null = null,
): ResultListRow {
	return { key, text: t(text), reference, note: note ? t(note) : null };
}

function standupSections(): ResultSection[] {
	const list = (key: string, rows: ResultListRow[]): ResultElement => ({ kind: "list", key, rows });
	const yesterday = [
		row(
			"y1",
			"commandResult.sample.standup.y1",
			referenceOf("pull", 812, { state: "merged", ci: passed }),
		),
		row(
			"y2",
			"commandResult.sample.standup.y2",
			referenceOf("pull", 815, { state: "merged", ci: passed }),
		),
		row("y3", "commandResult.sample.standup.y3", referenceOf("issue", 640, { state: "closed" })),
	];
	const today = [
		row(
			"t1",
			"commandResult.sample.standup.t1",
			referenceOf("pull", 821, {
				state: "open",
				ci: { state: "running", done: 3, total: 5, failed: 0 },
			}),
		),
		row("t2", "commandResult.sample.standup.t2", referenceOf("issue", 826, { state: "open" })),
		row("t3", "commandResult.sample.standup.t3"),
	];
	const needsYou = [
		row("n1", "commandResult.sample.standup.n1", null, "commandResult.sample.standup.n1Note"),
		row(
			"n2",
			"commandResult.sample.standup.n2",
			referenceOf("pull", 819, {
				state: "open",
				ci: { state: "failed", done: 5, total: 5, failed: 1 },
			}),
		),
	];
	return [
		section("yesterday", "commandResult.sample.standup.yesterday", [list("y", yesterday)], "3"),
		section("today", "commandResult.sample.standup.today", [list("t", today)], "3"),
		section("needs-you", "commandResult.sample.standup.needsYou", [list("n", needsYou)], "2"),
	];
}

const queueHunk = `@@ -38,9 +38,17 @@ export class UploadQueue {
   async finish(upload: Upload, result: Result) {
-    if (!result.ok) {
-      return this.fail(upload, result.error);
-    }
+    const attempts = this.attempts.get(upload.id) ?? 0;
+    if (!result.ok && attempts < maxAttempts) {
+      await sleep(backoff(attempts));
+      this.attempts.set(upload.id, attempts + 1);
+      return this.retry(upload);
+    }
+    if (!result.ok) {
+      return this.fail(upload, result.error);
+    }
     this.done.add(upload.id);
     this.emit("done", upload);
   }`;

const retryHunk = `@@ -1,3 +1,12 @@
 import { sleep } from "./time";
+
+export const maxAttempts = 3;
+
+/** The delay before the next try: 250 ms, then doubling. */
+export function backoff(attempts: number): number {
+  return 250 * 2 ** attempts;
+}
+
 export type Result = { ok: true } | { ok: false; error: Error };`;

const before = `%%{init: {"sequence": {"mirrorActors": false}}}%%
sequenceDiagram
  participant Q as UploadQueue
  participant S as Server
  Q->>S: upload
  S-->>Q: network error
  Q->>Q: fail(upload)`;

const after = `%%{init: {"sequence": {"mirrorActors": false}}}%%
sequenceDiagram
  participant Q as UploadQueue
  participant S as Server
  Q->>S: upload
  S-->>Q: network error
  Q->>Q: sleep(backoff(n))
  Q->>S: retry (up to 3)
  S-->>Q: ok
  Q->>Q: done(upload)`;

function finding(
	key: string,
	severity: FindingSeverity,
	path: string,
	line: number,
	title: TranslationKey,
	note: TranslationKey,
): ResultFinding {
	return {
		key,
		severity,
		severityLabel: t(`commandResult.severity.${severity}`),
		severityTone: severityTones[severity],
		location: `${path}:${line}`,
		path,
		line,
		title: t(title),
		note: t(note),
	};
}

function diffOf(
	key: string,
	path: string,
	hunk: string,
	findings: readonly ResultFinding[],
): ResultDiff {
	const rows = withFindings(toDiffRows(hunk), path, findings);
	const { added, removed } = diffCounts(rows);
	return { key, path, counts: `+${added} −${removed}`, rows };
}

function reviewSections(): ResultSection[] {
	const queue = "apps/web/src/upload/queue.ts";
	const retry = "apps/web/src/upload/retry.ts";
	const findings = [
		finding(
			"f1",
			"high",
			queue,
			42,
			"commandResult.sample.review.f1",
			"commandResult.sample.review.f1Note",
		),
		finding(
			"f2",
			"medium",
			retry,
			6,
			"commandResult.sample.review.f2",
			"commandResult.sample.review.f2Note",
		),
		finding(
			"f3",
			"low",
			retry,
			7,
			"commandResult.sample.review.f3",
			"commandResult.sample.review.f3Note",
		),
	];
	return [
		section("overview", "commandResult.sample.review.overview", [
			{ kind: "text", key: "summary", body: t("commandResult.sample.review.summary") },
			{
				kind: "facts",
				key: "facts",
				facts: [
					{ label: t("commandResult.sample.review.facts.files"), value: "4" },
					{ label: t("commandResult.sample.review.facts.lines"), value: "+48 −12" },
					{
						label: t("commandResult.sample.review.facts.tests"),
						value: t("commandResult.sample.review.facts.testsValue"),
					},
					{
						label: t("commandResult.sample.review.facts.risk"),
						value: t("commandResult.sample.review.facts.riskValue"),
					},
				],
			},
		]),
		section("diagrams", "commandResult.sample.review.diagrams", [
			{
				kind: "diagram",
				key: "before",
				caption: t("commandResult.sample.review.before"),
				source: before,
			},
			{
				kind: "diagram",
				key: "after",
				caption: t("commandResult.sample.review.after"),
				source: after,
			},
		]),
		section(
			"changes",
			"commandResult.sample.review.changes",
			[
				{ kind: "diff", key: "queue", diff: diffOf("queue", queue, queueHunk, findings) },
				{ kind: "diff", key: "retry", diff: diffOf("retry", retry, retryHunk, findings) },
			],
			"2",
		),
		section(
			"findings",
			"commandResult.sample.review.findings",
			findings.map((f) => ({ kind: "finding", key: f.key, finding: f })),
			"3",
		),
	];
}

function standup(state: ResultState, key: string): CommandResultViewModel {
	const sections = standupSections();
	return {
		key,
		frame: frame(state, "standup", {
			headline: state === "done" ? t("commandResult.sample.standup.headline") : null,
		}),
		sections: state === "done" ? sections : waiting(sections),
	};
}

function review(state: ResultState, key: string): CommandResultViewModel {
	const sections = reviewSections();
	const answered = state === "done" || state === "superseded";
	return {
		key,
		frame: frame(state, "review", {
			headline: answered ? t("commandResult.sample.review.headline") : null,
			outcome: answered
				? { label: t("commandResult.sample.review.outcome"), tone: "warning" }
				: null,
			reason: state === "failed" ? t("commandResult.sample.failedReason") : null,
			...(state === "queued" ? { meta: t("commandResult.sample.queuedNote") } : {}),
		}),
		// Done: the answer. Queued or running: the declared sections, empty. Failed or superseded: the frame alone.
		sections:
			state === "done"
				? sections
				: state === "queued" || state === "running"
					? waiting(sections)
					: [],
	};
}

const sectionLabel = (s: ResultSection) => (s.count ? `${s.title} ${s.count}` : s.title);

/** A section by its declared id; the samples always declare it. */
function sectionOf(sections: readonly ResultSection[], id: string): ResultSection {
	const found = sections.find((s) => s.id === id);
	if (!found) {
		throw new Error(`no section ${id}`);
	}
	return found;
}

/** The findings with the diff lines around them, one excerpt per file and group of findings close together. */
function findingExcerpts(sections: readonly ResultSection[]): FindingExcerpt[] {
	const elements = sections.flatMap((s) => s.elements);
	const findings = elements.flatMap((e) => (e.kind === "finding" ? [e.finding] : []));
	return elements
		.flatMap((e) => (e.kind === "diff" ? [e.diff] : []))
		.flatMap((diff) =>
			nearbyGroups(findings.filter((f) => f.path === diff.path)).flatMap((group) => {
				const rows = excerptAround(
					diff.rows,
					group.map((f) => f.line),
				);
				const key = `${diff.key}-${group.map((f) => f.key).join("-")}`;
				return rows.length > 0 ? [{ key, diff: { ...diff, key, rows } }] : [];
			}),
		);
}

function standupLayout(
	kind: "columns" | "stacked",
	sections: readonly ResultSection[],
): ResultLayout {
	if (kind === "columns") {
		return { kind, sections };
	}
	// Stacked reads top to bottom, so what needs you comes first.
	const needsYou = sectionOf(sections, "needs-you");
	return { kind, sections: [needsYou, ...sections.filter((s) => s !== needsYou)] };
}

function reviewLayout(kind: "tabs" | "findings", sections: readonly ResultSection[]): ResultLayout {
	if (kind === "tabs") {
		return {
			kind,
			sections,
			tabs: sections.map((s) => ({ id: s.id, label: sectionLabel(s) })),
			// The specimen opens on the diffs, where the findings sit on their lines.
			defaultTab: "changes",
		};
	}
	const changes = sectionOf(sections, "changes");
	return {
		kind,
		overview: sectionOf(sections, "overview"),
		findingsTitle: sectionLabel(sectionOf(sections, "findings")),
		excerpts: findingExcerpts(sections),
		diagrams: sectionOf(sections, "diagrams"),
		changes,
		changesLabel: t("commandResult.allChanges", { count: changes.elements.length }),
	};
}

/**
 * The specimens of #752: the frame queued, running, failed and superseded (a done one is in every variant), then
 * `/standup` and `/review` in two layouts each, drawn from the same results so only the layout differs.
 */
export function commandResultSpecimens(): CommandResultSpecimens {
	return {
		title: t("commandResult.specimens.title"),
		description: t("commandResult.specimens.description"),
		frames: {
			title: t("commandResult.specimens.frames"),
			results: [
				review("queued", "queued"),
				review("running", "running"),
				review("failed", "failed"),
				review("superseded", "superseded"),
			],
		},
		standup: {
			title: t("commandResult.specimens.standup"),
			variants: [
				{
					key: "columns",
					name: t("commandResult.variant.columns"),
					description: t("commandResult.variant.columns.description"),
					result: standup("done", "standup-columns"),
					layout: standupLayout("columns", standupSections()),
				},
				{
					key: "sections",
					name: t("commandResult.variant.sections"),
					description: t("commandResult.variant.sections.description"),
					result: standup("done", "standup-sections"),
					layout: standupLayout("stacked", standupSections()),
				},
			],
		},
		review: {
			title: t("commandResult.specimens.review"),
			variants: [
				{
					key: "tabs",
					name: t("commandResult.variant.tabs"),
					description: t("commandResult.variant.tabs.description"),
					result: review("done", "review-tabs"),
					layout: reviewLayout("tabs", reviewSections()),
				},
				{
					key: "findings",
					name: t("commandResult.variant.findings"),
					description: t("commandResult.variant.findings.description"),
					result: review("done", "review-findings"),
					layout: reviewLayout("findings", reviewSections()),
				},
			],
		},
	};
}
