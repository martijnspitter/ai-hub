// biome-ignore-all lint/suspicious/noTemplateCurlyInString: the fixtures are made-up code, template strings included
// The diffs the in-memory stand-in holds (#443): wire-shaped JSON (docs/design/diff-view.md §4), read through the same
// `toDiffDocument` the hub's content will be. Made-up code of acme/web-app; the sizes are what the view must cope with.

type WireFile = Record<string, unknown>;

/** A hunk from its lines, each starting with its kind (` `, `+` or `-`): the line numbers follow from `oldStart`/`newStart`. */
function hunk(oldStart: number, newStart: number, header: string, body: readonly string[]) {
	let o = oldStart;
	let n = newStart;
	const lines = body.map((line) => {
		const t = line[0] ?? " ";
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
		header,
		lines,
	};
}

function file(
	path: string,
	status: string,
	hunks: ReturnType<typeof hunk>[],
	extra: WireFile = {},
): WireFile {
	const lines = hunks.flatMap((h) => h.lines);
	return {
		path,
		old_path: null,
		status,
		binary: false,
		language: path.endsWith(".md") ? "markdown" : path.endsWith(".yaml") ? "yaml" : "typescript",
		additions: lines.filter((l) => l.t === "+").length,
		deletions: lines.filter((l) => l.t === "-").length,
		collapsed: null,
		hunks,
		...extra,
	};
}

const exportJob = file("src/jobs/export-job.ts", "modified", [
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

const retry = file("src/jobs/retry.ts", "added", [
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

const retryTest = file("src/jobs/export-job.test.ts", "modified", [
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

const jobsDoc = file("docs/jobs.md", "modified", [
	hunk(8, 8, "Exports", [
		" Exports run on the worker.",
		"+A failing upload is retried up to five times, with a capped delay.",
		" ",
	]),
]);

const lockfile = file(
	"pnpm-lock.yaml",
	"modified",
	[
		hunk(1210, 1210, "", [
			" '@acme/storage@2.1.0':",
			"-  resolution: {integrity: sha512-aaaaaaaaaaaa}",
			"+  resolution: {integrity: sha512-bbbbbbbbbbbb}",
			" ",
		]),
	],
	{ additions: 412, deletions: 388, collapsed: { reason: "lockfile", lines: 800 } },
);

const generated = file(
	"src/api/client.gen.ts",
	"modified",
	[
		hunk(40, 40, "", [
			" export const version = 3;",
			"-export const build = 11;",
			"+export const build = 12;",
		]),
	],
	{ additions: 16, deletions: 0, collapsed: { reason: "generated", lines: 16 } },
);

const wireBase = {
	type: "diff",
	version: 1,
	thread_id: "thr_01fixturediffs",
	source: {
		kind: "worktree",
		repo: "acme/web-app",
		worktree: "agent/export-retry",
		pr: null,
		proposal: false,
	},
	base: { ref: "main", sha: "4e1c9d2a7b0f3c58e6d19a24b7f0c3e85d2a1b69" },
	head: { ref: "agent/export-retry", sha: null, dirty: true },
	context_lines: 3,
};

function stats(files: WireFile[]) {
	return {
		files: files.length,
		additions: files.reduce((sum, f) => sum + (f.additions as number), 0),
		deletions: files.reduce((sum, f) => sum + (f.deletions as number), 0),
		collapsed: files.filter((f) => f.collapsed !== null).length,
	};
}

function document(id: string, title: string, files: WireFile[], extra: WireFile = {}): WireFile {
	return { ...wireBase, id, title, supersedes: null, stats: stats(files), files, ...extra };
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
		return file(
			`${folder}/module-${String(i).padStart(2, "0")}.ts`,
			i % 9 === 0 ? "added" : "modified",
			[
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
			],
		);
	});
	const renamed = file(
		"src/lib/util.ts",
		"renamed",
		[
			hunk(1, 1, "", [
				" export const noop = () => {};",
				"-export const old = 1;",
				"+export const current = 1;",
			]),
		],
		{ old_path: "src/old/util.ts" },
	);
	const binary = file("assets/logo.png", "modified", [], {
		binary: true,
		language: null,
		collapsed: { reason: "binary", lines: null },
		size: { old: 4096, new: 5120 },
	});
	const huge = file("data/export.json", "modified", [], {
		language: "json",
		additions: 4000,
		deletions: 812,
		collapsed: { reason: "large", lines: 4812 },
	});
	const excluded = file("config/local.env", "added", [], {
		language: null,
		additions: 12,
		collapsed: { reason: "excluded", lines: 12 },
	});
	return [...regular, renamed, binary, lockfile, generated, huge, excluded].slice(0, 30);
}

/** The fixture documents by artifact id, with the chain each belongs to. */
export const fixtureDiffs: readonly {
	readonly versions: readonly string[];
	readonly wire: WireFile;
}[] = [
	{
		versions: ["art_fixture_small_1", "art_fixture_small_2"],
		wire: document("art_fixture_small_1", "Retry with capped backoff", smallV1Files),
	},
	{
		versions: ["art_fixture_small_1", "art_fixture_small_2"],
		wire: document("art_fixture_small_2", "Retry with capped backoff", smallV2Files, {
			supersedes: "art_fixture_small_1",
		}),
	},
	{
		versions: ["art_fixture_large"],
		wire: document("art_fixture_large", "Split the billing module", largeFiles(), {
			source: { kind: "pr", repo: "acme/web-app", worktree: null, pr: 842, proposal: false },
			head: {
				ref: "feature/billing-split",
				sha: "9b2d7e41c0a85f36d4e1b7a290c8f5e3a61d0b47",
				dirty: false,
			},
		}),
	},
];
