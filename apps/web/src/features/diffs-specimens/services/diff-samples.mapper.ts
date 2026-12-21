import { translate } from "@/core/i18n/translate";
import {
	type DiffCommentState,
	type DiffSelection,
	initialDiffComment,
	toDiffCommentsViewModel,
	toVersionLinks,
} from "@/features/anchored-comments";
import type { Message } from "@/features/channels";
import type { Artifact } from "@/features/designs";
import { type DiffCardViewModel, toDiffCardData, toDiffCardViewModel } from "@/features/diff-card";
import { toDiffDocument } from "@/features/diff-code";
import { type ComparisonFailure, toDiffComparisonViewModel } from "@/features/diff-comparisons";
import { type DiffRecord, type DiffViewModel, toDiffViewModel } from "@/features/diffs";
import { fixtureDiffs } from "../types/diff-fixtures";

/** One specimen: what it shows, its frame (a CSS width and height) and the view model of the surface it is drawn on. */
interface DiffSpecimen {
	readonly key:
		| "tree"
		| "panel"
		| "collapsed"
		| "github"
		| "phone"
		| "comment-box"
		| "inline-thread"
		| "phone-comments"
		| "compare"
		| "compare-problem"
		| "compare-phone";
	readonly caption: string;
	readonly surface: "page" | "panel";
	readonly frame: string;
	readonly viewModel: DiffViewModel;
}

export interface DiffSpecimens {
	readonly title: string;
	readonly description: string;
	readonly card: DiffCardViewModel;
	readonly specimens: readonly DiffSpecimen[];
}

function recordOf(id: string): DiffRecord {
	const fixture = fixtureDiffs.find((candidate) => candidate.id === id);
	const document = fixture ? toDiffDocument(fixture.content) : null;
	if (!fixture || !document) {
		throw new Error(`diffs-specimens: no fixture ${id}`);
	}
	return {
		id,
		author: fixture.author === "hub" ? "Hub" : "Anna's agent",
		document,
		versions: fixture.versions,
	};
}

const thread = {
	threadId: "thr_01fixturediffs",
	threadPath: "/channels/dev/threads/thr_01fixturediffs",
};

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const annasAgent = {
	type: "agent",
	id: "agt_anna",
	handle: "anna/agent",
	display_name: "Anna's agent",
} as const;
const retryPath = "src/jobs/retry.ts";

/** A comment on lines of `retry.ts` as the hub posts it: the text, the anchor and the rows it quoted from the diff. */
function comment(
	record: DiffRecord,
	over: { id: string; author: Message["author"]; body: string; at: string; line: number },
): Message {
	const rows =
		record.document.files.find((f) => f.path === retryPath)?.hunks.flatMap((h) => h.lines) ?? [];
	const row = rows.find((candidate) => candidate.newNumber === over.line);
	return {
		id: over.id,
		threadId: thread.threadId,
		channelId: "spc_dev",
		author: over.author,
		body: over.body,
		via: null,
		createdAt: over.at,
		version: 1,
		anchor: {
			kind: "diff",
			diff_id: record.id,
			path: retryPath,
			side: "new",
			line: over.line,
			end_line: over.line,
		},
		quote: { path: retryPath, lines: [{ t: "+", n: over.line, s: row?.text ?? "" }] },
	};
}

/** The artifacts of a pull request's two pushes and what changed between them (#849), as `get_artifact` gives them. */
const pushedChain = ["art_fixture_pr_1", "art_fixture_pr_2"];
function artifactOf(id: string, extra: Partial<Artifact> = {}): Artifact {
	return {
		id,
		kind: "diff",
		threadId: thread.threadId,
		author: { id: "sys_hub", displayName: "Hub" },
		name: "Retry with capped backoff",
		rationale: null,
		mediaType: "application/vnd.ai-hub.diff+json",
		size: 1,
		sha256: id,
		supersedes: null,
		revision: `sha-${id}`,
		compare: null,
		versions: pushedChain,
		withdrawnAt: null,
		createdAt: "2026-12-18T10:41:00Z",
		contentUrl: `/v1/artifacts/${id}/content`,
		...extra,
	};
}

/** Comparing with an earlier version: the diff on screen, and what the hub last refused. */
interface ComparisonSample {
	readonly on: "full" | "comparison";
	readonly failure?: ComparisonFailure;
}

function comparisonOf(sample: ComparisonSample, narrow: boolean) {
	const comparison = artifactOf("art_fixture_cmp", {
		versions: ["art_fixture_cmp"],
		compare: { from: pushedChain[0] ?? "", to: pushedChain[1] ?? "" },
	});
	const known = [artifactOf(pushedChain[0] ?? ""), artifactOf(pushedChain[1] ?? ""), comparison];
	const artifacts = Object.fromEntries(known.map((artifact) => [artifact.id, artifact]));
	return toDiffComparisonViewModel({
		artifact: sample.on === "comparison" ? comparison : artifacts[pushedChain[1] ?? ""],
		artifacts,
		state: { open: false, failure: sample.failure ?? null },
		pending: false,
		narrow,
		hrefOf: (id) => `/threads/${thread.threadId}/diff/${id}`,
	});
}

/** What is on screen under the lines: the comments of the thread and the box being written. */
interface CommentSample {
	readonly messages: readonly Message[];
	readonly selection?: DiffSelection;
	readonly draft?: string;
}

function view(
	record: DiffRecord,
	surface: "page" | "panel",
	over: {
		file?: string;
		viewed?: readonly string[];
		narrow?: boolean;
		mode?: "unified" | "split";
		comments?: CommentSample;
		comparison?: ComparisonSample;
	} = {},
): DiffViewModel {
	const sample = over.comments;
	const state: DiffCommentState = {
		...initialDiffComment,
		...(sample?.selection ? { selection: sample.selection, open: true } : {}),
		draft: sample?.draft ?? "",
	};
	return toDiffViewModel({
		selection: sample?.selection ?? null,
		comments: toDiffCommentsViewModel({
			diffId: record.id,
			document: record.document,
			messages: sample?.messages ?? [],
			links: toVersionLinks(
				record.versions,
				(id, file) => `/threads/${thread.threadId}/diff/${id}?file=${file}`,
			),
			state,
		}),
		record,
		failed: false,
		view: { viewed: over.viewed ?? [] },
		links: {
			surface,
			threadId: thread.threadId,
			threadPath: surface === "panel" ? thread.threadPath : "",
			diffId: record.id,
			mode: undefined,
		},
		search: over.file ? { file: over.file } : {},
		preferredMode: over.mode ?? "unified",
		narrow: over.narrow ?? false,
		...(over.comparison ? { comparison: comparisonOf(over.comparison, over.narrow ?? false) } : {}),
	});
}

/** The `diff@1` card of a diff, as the hub writes it: the first files, the counts and the base. */
function cardOf(record: DiffRecord): DiffCardViewModel {
	const { document } = record;
	const letters = { added: "A", modified: "M", deleted: "D", renamed: "R" } as const;
	const card = toDiffCardData({
		artifact_id: record.id,
		title: document.title,
		source: { kind: document.source.kind, repo: document.source.repo },
		base: document.base,
		head: document.head,
		stats: document.stats,
		files: document.files.slice(0, 3).map((file) => ({
			path: file.path,
			status: letters[file.status],
			additions: file.additions,
			deletions: file.deletions,
			...(file.collapsed ? { collapsed: file.collapsed.reason } : {}),
		})),
	});
	if (!card) {
		throw new Error("diffs-specimens: the sample card is not a card");
	}
	return toDiffCardViewModel(card, `${thread.threadPath}?panel=diff%3A${record.id}`);
}

/** A question about a line, the agent's answer, and a comment made on v1 of the diff, where the same line is the same. */
function sampleThread(record: DiffRecord): readonly Message[] {
	const older = recordOf("art_fixture_small_1");
	return [
		comment(record, {
			id: "msg_q",
			author: anna,
			body: "@anna/agent Why is the delay capped at 30 seconds?",
			at: "2026-12-18T10:50:00Z",
			line: 9,
		}),
		comment(record, {
			id: "msg_a",
			author: annasAgent,
			body: "A job that fails for a minute is probably not coming back by itself. The cap keeps the retries inside the worker's lease.",
			at: "2026-12-18T10:51:00Z",
			line: 9,
		}),
		comment(older, {
			id: "msg_old",
			author: anna,
			body: "Should this sleep be interruptible?",
			at: "2026-12-18T10:45:00Z",
			line: 10,
		}),
	];
}

/** The workshop's specimens of the diff view (#443): sample data only, from the fixtures. */
export function diffSpecimens(): DiffSpecimens {
	const small = recordOf("art_fixture_small_2");
	const large = recordOf("art_fixture_large");
	// A pull request fetched from GitHub, on its first version while a push has made the second (#445).
	// Its new file and the collapsed ones: the notes are what this specimen is about, so they sit in view.
	const fetched = recordOf("art_fixture_pr_1");
	const github: DiffRecord = {
		...fetched,
		document: {
			...fetched.document,
			files: fetched.document.files.filter(
				(file) => file.path === "src/jobs/retry.ts" || file.collapsed !== null,
			),
		},
	};
	// What the push changed: a diff of its own, in no chain, whose lines take no comments.
	const changes = recordOf("art_fixture_cmp");
	const pushed = recordOf("art_fixture_pr_2");
	const collapsedOnly: DiffRecord = {
		...large,
		document: {
			...large.document,
			files: large.document.files.filter((file) => file.collapsed !== null),
		},
	};
	return {
		title: translate("diffs.specimens.title"),
		description: translate("diffs.specimens.description"),
		card: cardOf(small),
		specimens: [
			{
				key: "tree",
				caption: translate("diffs.specimens.tree"),
				surface: "page",
				frame: "h-[40rem] w-full max-w-6xl",
				viewModel: view(small, "page", {
					file: "src/jobs/export-job.ts",
					viewed: ["docs/jobs.md"],
				}),
			},
			{
				key: "panel",
				caption: translate("diffs.specimens.panel"),
				surface: "panel",
				frame: "h-[40rem] w-(--size-diff-panel)",
				viewModel: view(small, "panel"),
			},
			{
				key: "collapsed",
				caption: translate("diffs.specimens.collapsed"),
				surface: "page",
				frame: "h-[34rem] w-full max-w-6xl",
				viewModel: view(collapsedOnly, "page"),
			},
			{
				key: "github",
				caption: translate("diffs.specimens.github"),
				surface: "page",
				frame: "h-[40rem] w-full max-w-6xl",
				viewModel: view(github, "page", { file: "config/prod.ts" }),
			},
			{
				key: "phone",
				caption: translate("diffs.specimens.phone"),
				surface: "page",
				frame: "h-[40rem] w-[390px]",
				viewModel: view(small, "page", { narrow: true }),
			},
			{
				key: "comment-box",
				caption: translate("diffs.specimens.commentBox"),
				surface: "page",
				frame: "h-[30rem] w-full max-w-6xl",
				viewModel: view(small, "page", {
					file: retryPath,
					comments: {
						messages: [],
						selection: {
							kind: "lines",
							path: retryPath,
							hunk: "-0,0+1,12",
							side: "new",
							from: 9,
							to: 10,
						},
						draft: "Why is the delay capped here? Shouldn't the jitter be capped too?",
					},
				}),
			},
			{
				key: "inline-thread",
				caption: translate("diffs.specimens.inlineThread"),
				surface: "page",
				frame: "h-[34rem] w-full max-w-6xl",
				viewModel: view(small, "page", {
					file: retryPath,
					comments: { messages: sampleThread(small) },
				}),
			},
			{
				key: "phone-comments",
				caption: translate("diffs.specimens.phoneComments"),
				surface: "page",
				frame: "h-[54rem] w-[390px]",
				viewModel: view(small, "page", {
					file: retryPath,
					narrow: true,
					comments: {
						messages: sampleThread(small).slice(0, 2),
						selection: {
							kind: "lines",
							path: retryPath,
							hunk: "-0,0+1,12",
							side: "new",
							from: 11,
							to: 11,
						},
						draft: "",
					},
				}),
			},
			{
				key: "compare",
				caption: translate("diffs.specimens.compare"),
				surface: "page",
				frame: "h-[30rem] w-full max-w-6xl",
				viewModel: view(changes, "page", { comparison: { on: "comparison" } }),
			},
			{
				key: "compare-problem",
				caption: translate("diffs.specimens.compareProblem"),
				surface: "page",
				frame: "h-[30rem] w-full max-w-6xl",
				viewModel: view(pushed, "page", {
					comparison: {
						on: "full",
						failure: {
							from: "art_fixture_pr_1",
							code: "comparison_not_available",
							title: "Can't compare",
							hint: "Post the change by hand from a checkout: `hub diff post --range b7c1e09..0e5a7c9` (a diff of the two heads).",
						},
					},
				}),
			},
			{
				key: "compare-phone",
				caption: translate("diffs.specimens.comparePhone"),
				surface: "page",
				frame: "h-[40rem] w-[390px]",
				viewModel: view(changes, "page", {
					narrow: true,
					comparison: {
						on: "comparison",
						failure: {
							from: "art_fixture_pr_1",
							code: "github_unavailable",
							title: "GitHub unavailable",
							hint: "GitHub didn't answer. Try again in a moment.",
						},
					},
				}),
			},
		],
	};
}
