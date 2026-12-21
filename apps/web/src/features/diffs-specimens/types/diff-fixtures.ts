// biome-ignore-all lint/suspicious/noTemplateCurlyInString: the fixtures are made-up code, template strings included
// The diffs of the workshop's specimens and of the e2e specs' hub (#443): the hub's own JSON (`DiffContentV1`, what
// `get_artifact_content` serves), as `hub diff post` would send it. Made-up code of acme/web-app; the sizes are what
// the view must cope with. Types only are imported, so Playwright reads it too (e2e/diffs-mocks.ts).
import type { components } from "@/shared/api/schema.gen";

type DiffContentV1 = components["schemas"]["DiffContentV1"];
type WireFile = components["schemas"]["DiffFile"];
type WireHunk = components["schemas"]["DiffHunk"];

/** A hunk from its lines, each starting with its kind (` `, `+` or `-`): the line numbers follow from `oldStart`/`newStart`. */
function hunk(
	oldStart: number,
	newStart: number,
	header: string,
	body: readonly string[],
): WireHunk {
	let o = oldStart;
	let n = newStart;
	const lines = body.map((line): WireHunk["lines"][number] => {
		const t = (line[0] ?? " ") as " " | "+" | "-";
		const s = line.slice(1);
		if (t === "+") {
			return { t, n: n++, s };
		}
		if (t === "-") {
			return { t, o: o++, s };
		}
		return { t, o: o++, n: n++, s };
	});
	return {
		old_start: oldStart,
		old_lines: o - oldStart,
		new_start: newStart,
		new_lines: n - newStart,
		...(header === "" ? {} : { header }),
		lines,
	};
}

function file(
	path: string,
	status: WireFile["status"],
	hunks: WireHunk[],
	extra: Partial<WireFile> = {},
): WireFile {
	const lines = hunks.flatMap((h) => h.lines);
	return {
		path,
		status,
		additions: lines.filter((l) => l.t === "+").length,
		deletions: lines.filter((l) => l.t === "-").length,
		hunks,
		...extra,
	};
}

/** A file the author collapsed: its counts stay, its hunks are not in the diff. */
function collapsed(
	path: string,
	status: WireFile["status"],
	counts: { additions: number; deletions: number },
	collapse: NonNullable<WireFile["collapsed"]>,
): WireFile {
	return { path, status, ...counts, collapsed: collapse, hunks: [] };
}

const exportJob = file("src/jobs/export-job.ts", "M", [
	hunk(14, 14, "export async function runExport(job: ExportJob)", [
		" import { storage } from '../storage';",
		"+import { withRetry } from './retry';",
		" ",
		" export async function runExport(job: ExportJob): Promise<void> {",
		"-  const file = await storage.put(job.path, await render(job));",
		"+  // Storage fails now and then; a few quick retries are cheaper than a failed job.",
		"+  const file = await withRetry(async () => storage.put(job.path, await render(job)), {",
		"+    attempts: 5,",
		"+    seed: job.id,",
		"+  });",
		"   await job.markDone(file.url);",
		"-  log.info(`export ${job.id} done`);",
		"+  log.info(`export ${job.id} done after ${file.attempts} attempt(s)`);",
		" }",
	]),
]);

const retry = file("src/jobs/retry.ts", "A", [
	hunk(0, 1, "", [
		"+const MAX_DELAY_MS = 30_000;",
		"+",
		"+type RetryOptions = { attempts: number; seed: string; base?: number };",
		"+",
		"+export async function withRetry<T>(fn: () => Promise<T>, o: RetryOptions): Promise<T> {",
		"+  const base = o.base ?? 250;",
		"+  for (let attempt = 0; ; attempt++) {",
		"+    try { return await fn(); } catch (err) { if (attempt + 1 >= o.attempts) throw err; }",
		"+    const delay = Math.min(base * 2 ** attempt, MAX_DELAY_MS);",
		"+    await sleep(delay + jitter(o.seed, attempt));",
		"+  }",
		"+}",
	]),
]);

const retryTest = file("src/jobs/export-job.test.ts", "M", [
	hunk(31, 31, "describe('runExport', () => {", [
		" it('marks the job done', async () => {",
		"-  await runExport(job);",
		"+  await runExport(job);",
		"+  expect(job.status).toBe('done');",
		" });",
		" ",
		"+it('retries a failing upload', async () => {",
		"+  storage.put.mockRejectedValueOnce(new Error('timeout'));",
		"+  await runExport(job);",
		"+  expect(storage.put).toHaveBeenCalledTimes(2);",
		"+});",
	]),
]);

const jobsDoc = file("docs/jobs.md", "M", [
	hunk(8, 8, "Exports", [
		" Exports run on the worker.",
		"+A failing upload is retried up to five times, with a capped delay.",
		" ",
	]),
]);

const lockfile = collapsed(
	"pnpm-lock.yaml",
	"M",
	{ additions: 412, deletions: 388 },
	{ reason: "lock", lines: 800 },
);

const generated = collapsed(
	"src/api/client.gen.ts",
	"M",
	{ additions: 16, deletions: 0 },
	{ reason: "generated", lines: 16 },
);

const base = {
	version: 1,
	source: { kind: "worktree", repo: "acme/web-app", worktree: "agent/export-retry" },
	base: { ref: "main", sha: "4e1c9d2a7b0f3c58e6d19a24b7f0c3e85d2a1b69" },
	head: { ref: "agent/export-retry", dirty: true },
	context_lines: 3,
} as const;

function document(
	title: string,
	files: WireFile[],
	extra: Partial<DiffContentV1> = {},
): DiffContentV1 {
	return {
		...base,
		title,
		stats: {
			files: files.length,
			additions: files.reduce((sum, f) => sum + f.additions, 0),
			deletions: files.reduce((sum, f) => sum + f.deletions, 0),
			collapsed: files.filter((f) => f.collapsed !== undefined).length,
		},
		files,
		...extra,
	};
}

/** Two versions of one small diff: the second adds the test. */
const smallV1Files = [exportJob, retry];
const smallV2Files = [jobsDoc, exportJob, retry, retryTest, lockfile, generated];

/** A diff of 30 files: folders, a rename, a binary, a lock file, generated, large and excluded files. */
function largeFiles(): WireFile[] {
	const regular = Array.from({ length: 24 }, (_, i) => {
		const folder = ["src/billing", "src/export", "src/search", "src/ui"][i % 4];
		const body = Array.from({ length: 6 + ((i * 7) % 40) }, (_, line) =>
			line % 5 === 0
				? `-  const value${line} = compute(${line});`
				: `+  const value${line} = compute(${line}, ${i});`,
		);
		return file(`${folder}/module-${String(i).padStart(2, "0")}.ts`, i % 9 === 0 ? "A" : "M", [
			hunk(10, 10, `export function module${i}()`, [" function module() {", ...body, " }"]),
			...(i % 3 === 0
				? [
						hunk(80, 80 + body.length, "", [
							" const tail = 1;",
							"+const tail2 = 2;",
							" const tail3 = 3;",
						]),
					]
				: []),
		]);
	});
	const renamed = file(
		"src/lib/util.ts",
		"R",
		[
			hunk(1, 1, "", [
				" export const noop = () => {};",
				"-export const old = 1;",
				"+export const current = 1;",
			]),
		],
		{ old_path: "src/old/util.ts" },
	);
	const binary = collapsed(
		"assets/logo.png",
		"M",
		{ additions: 0, deletions: 0 },
		{ reason: "binary" },
	);
	const huge = collapsed(
		"data/export.json",
		"M",
		{ additions: 4000, deletions: 812 },
		{ reason: "large", lines: 4812 },
	);
	const excluded = collapsed(
		"config/local.env",
		"A",
		{ additions: 12, deletions: 0 },
		{ reason: "excluded", lines: 12 },
	);
	return [...regular, renamed, binary, lockfile, generated, huge, excluded].slice(0, 30);
}

/**
 * A pull request fetched from the GitHub connection (#445), as the hub stores it: a file withheld by the secret guard
 * (path and counts, no rows), a large one with its link on GitHub, and `omitted`, the files over the 500 it lists.
 * The second version is a push that added the test.
 */
const withheld = collapsed(
	"config/prod.ts",
	"M",
	{ additions: 4, deletions: 1 },
	{ reason: "withheld" },
);
const largeOnGithub = collapsed(
	"data/export.json",
	"M",
	{ additions: 4000, deletions: 812 },
	{
		reason: "large",
		lines: 4812,
		url: "https://github.com/acme/web-app/pull/812/files#diff-3f9a1c",
	},
);
const fromGithub = (files: WireFile[], sha: string) =>
	document("Retry with capped backoff", files, {
		source: { kind: "pr", repo: "acme/web-app", pr: 812 },
		head: { ref: "agent/export-retry", sha },
		omitted: { files: 20, url: "https://github.com/acme/web-app/pull/812/files" },
	});

const pushedFrom = "b7c1e09d4a3f6258e1d0c9b4a7f35e82d6c1a094";
const pushedTo = "0e5a7c93d1b8f2460a9e3c7d5b1f48a6c20d9e71";
const pushedAgain = "5d2f8a61c7e04b93a1d6f0e8b2c47a59e3d1f860";

/**
 * A commit fetched from the GitHub connection (#850), as the hub stores it: `source.kind` is `commit`, the head is its full
 * sha (`ref` the short one) and the base its first parent, and it has one version: a commit never changes. A file withheld
 * by the secret guard and a large one with its link on GitHub, as for a pull request.
 */
const commitSha = "4e1c9d2a7b8f0123456789abcdef0123456789ab";
const fromCommit = (files: WireFile[]) =>
	document("Retry with capped backoff", files, {
		source: { kind: "commit", repo: "acme/web-app" },
		base: { sha: "b7c1e09d4a3f6258e1d0c9b4a7f35e82d6c1a094" },
		head: { ref: commitSha.slice(0, 7), sha: commitSha },
	});

/** A fixture: the artifact's id and chain (`get_artifact`) and its content (`get_artifact_content`). */
export interface FixtureDiff {
	readonly id: string;
	/** Set on a comparison of two versions of another diff (#849): the versions, as `Artifact.compare` says. */
	readonly compare?: { readonly from: string; readonly to: string };
	/** Who posted it: the author's agent (`hub diff post`), or the hub itself (a diff fetched from GitHub, #445). */
	readonly author?: "agent" | "hub";
	/** The ids of its chain, oldest first, itself included. */
	readonly versions: readonly string[];
	readonly content: DiffContentV1;
}

export const fixtureDiffs: readonly FixtureDiff[] = [
	{
		id: "art_fixture_small_1",
		versions: ["art_fixture_small_1", "art_fixture_small_2"],
		content: document("Retry with capped backoff", smallV1Files),
	},
	{
		id: "art_fixture_small_2",
		versions: ["art_fixture_small_1", "art_fixture_small_2"],
		content: document("Retry with capped backoff", smallV2Files),
	},
	{
		id: "art_fixture_large",
		versions: ["art_fixture_large"],
		content: document("Split the billing module", largeFiles(), {
			source: { kind: "pr", repo: "acme/web-app", pr: 842 },
			head: { ref: "feature/billing-split", sha: "9b2d7e41c0a85f36d4e1b7a290c8f5e3a61d0b47" },
		}),
	},
	{
		id: "art_fixture_pr_1",
		author: "hub",
		versions: ["art_fixture_pr_1", "art_fixture_pr_2"],
		content: fromGithub([exportJob, retry, withheld, largeOnGithub], pushedFrom),
	},
	{
		id: "art_fixture_commit_1",
		author: "hub",
		versions: ["art_fixture_commit_1"],
		content: fromCommit([
			exportJob,
			retry,
			withheld,
			{
				...largeOnGithub,
				collapsed: {
					reason: "large",
					lines: 4812,
					url: `https://github.com/acme/web-app/commit/${commitSha}#diff-3f9a1c`,
				},
			},
		]),
	},
	{
		id: "art_fixture_pr_2",
		author: "hub",
		versions: ["art_fixture_pr_1", "art_fixture_pr_2"],
		content: fromGithub([exportJob, retry, retryTest, withheld, largeOnGithub], pushedTo),
	},
	// A second push to the same pull request (#849): the e2e's hub adds it while a comparison is open.
	{
		id: "art_fixture_pr_3",
		author: "hub",
		versions: ["art_fixture_pr_1", "art_fixture_pr_2", "art_fixture_pr_3"],
		content: fromGithub([exportJob, retry, retryTest, withheld, largeOnGithub], pushedAgain),
	},
	// What the push changed (#849): GitHub's compare of the two heads, which the hub keeps as a diff in no chain. Only the
	// test the push added; the files it left alone are not in it.
	{
		id: "art_fixture_cmp",
		author: "hub",
		compare: { from: "art_fixture_pr_1", to: "art_fixture_pr_2" },
		versions: ["art_fixture_cmp"],
		content: document("Retry with capped backoff · changes since b7c1e09", [retryTest], {
			source: { kind: "compare", repo: "acme/web-app" },
			base: { ref: "agent/export-retry", sha: pushedFrom },
			head: { ref: "agent/export-retry", sha: pushedTo },
		}),
	},
];
