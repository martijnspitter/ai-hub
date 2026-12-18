import { describe, expect, it } from "vitest";
import { toDiffDocument } from "../diff-document.adapter";

// The spec's example of a diff's content (`DiffContentV1`), as `get_artifact_content` serves it: a worktree diff
// (`head.dirty`, no head sha), a modified file, a new one, a rename, and a lock, a generated and a binary file collapsed.
const content = {
	version: 1,
	title: "Retry with capped backoff",
	source: { kind: "worktree", repo: "acme/web-app", worktree: "agent/export-retry" },
	base: { ref: "main", sha: "4e1c9d2a7b0f3c58e6d19a24b7f0c3e85d2a1b69" },
	head: { ref: "agent/export-retry", dirty: true },
	context_lines: 3,
	stats: { files: 6, additions: 458, deletions: 401, collapsed: 3 },
	files: [
		{
			path: "src/jobs/export-job.ts",
			status: "M",
			additions: 3,
			deletions: 1,
			hunks: [
				{
					old_start: 14,
					old_lines: 5,
					new_start: 14,
					new_lines: 7,
					header: "export async function runExport(job: ExportJob)",
					lines: [
						{ t: " ", o: 14, n: 14, s: "import { storage } from '../storage';" },
						{ t: "+", n: 15, s: "import { withRetry } from './retry';" },
						{ t: "-", o: 15, s: "  const file = await storage.put(job.path);" },
					],
				},
			],
		},
		{
			path: "src/jobs/retry.ts",
			status: "A",
			additions: 1,
			deletions: 0,
			hunks: [
				{
					old_start: 0,
					old_lines: 0,
					new_start: 1,
					new_lines: 1,
					lines: [{ t: "+", n: 1, s: "export const x = 1;" }],
				},
			],
		},
		{
			path: "src/jobs/export.test.ts",
			old_path: "src/jobs/export-job.test.ts",
			status: "R",
			additions: 0,
			deletions: 0,
			hunks: [],
		},
		{
			path: "pnpm-lock.yaml",
			status: "M",
			additions: 412,
			deletions: 388,
			collapsed: { reason: "lock", lines: 800 },
			hunks: [],
		},
		{
			path: "src/api/schema.gen.ts",
			status: "M",
			additions: 40,
			deletions: 12,
			collapsed: { reason: "generated", lines: 52 },
			hunks: [],
		},
		{
			path: "assets/logo.png",
			status: "M",
			additions: 0,
			deletions: 0,
			collapsed: { reason: "binary" },
			hunks: [],
		},
	],
};

describe("toDiffDocument", () => {
	it("reads the hub's JSON: a worktree has no head sha, a rename knows where it was", () => {
		const document = toDiffDocument(content);
		expect(document).toMatchObject({
			title: "Retry with capped backoff",
			source: { kind: "worktree", repo: "acme/web-app", worktree: "agent/export-retry", pr: null },
			base: { ref: "main", sha: "4e1c9d2a7b0f3c58e6d19a24b7f0c3e85d2a1b69" },
			head: { ref: "agent/export-retry", sha: null, dirty: true },
			stats: { files: 6, additions: 458, deletions: 401, collapsed: 3 },
		});
		expect(document?.files.map((f) => [f.path, f.status, f.oldPath])).toEqual([
			["src/jobs/export-job.ts", "modified", null],
			["src/jobs/retry.ts", "added", null],
			["src/jobs/export.test.ts", "renamed", "src/jobs/export-job.test.ts"],
			["pnpm-lock.yaml", "modified", null],
			["src/api/schema.gen.ts", "modified", null],
			["assets/logo.png", "modified", null],
		]);
	});

	it("reads rows with their numbers on the sides they are on, and a hunk's header", () => {
		const hunk = toDiffDocument(content)?.files[0]?.hunks[0];
		expect(hunk).toMatchObject({
			oldStart: 14,
			oldLines: 5,
			newStart: 14,
			newLines: 7,
			header: "export async function runExport(job: ExportJob)",
		});
		expect(hunk?.lines).toEqual([
			{ kind: " ", oldNumber: 14, newNumber: 14, text: "import { storage } from '../storage';" },
			{ kind: "+", oldNumber: null, newNumber: 15, text: "import { withRetry } from './retry';" },
			{
				kind: "-",
				oldNumber: 15,
				newNumber: null,
				text: "  const file = await storage.put(job.path);",
			},
		]);
	});

	it("reads why a file is collapsed, with how many rows were left out when the author knew", () => {
		const files = toDiffDocument(content)?.files ?? [];
		expect(files.map((f) => f.collapsed)).toEqual([
			null,
			null,
			null,
			{ reason: "lock", lines: 800 },
			{ reason: "generated", lines: 52 },
			{ reason: "binary", lines: null },
		]);
		expect(files.every((f) => (f.collapsed ? f.hunks.length === 0 : true))).toBe(true);
	});

	it("tolerates a kind of source and a reason a newer hub adds", () => {
		const document = toDiffDocument({
			...content,
			source: { kind: "proposal" },
			files: [{ ...content.files[3], collapsed: { reason: "huge" } }],
		});
		expect(document?.source.kind).toBe("other");
		expect(document?.files[0]?.collapsed).toEqual({ reason: "other", lines: null });
	});

	it("is null for what isn't a diff or can't be drawn: HTML, another version, an unknown status", () => {
		expect(toDiffDocument(null)).toBeNull();
		expect(toDiffDocument({ ...content, version: 2 })).toBeNull();
		expect(toDiffDocument({ ...content, files: undefined })).toBeNull();
		expect(
			toDiffDocument({ ...content, files: [{ ...content.files[0], status: "T" }] }),
		).toBeNull();
	});
});
