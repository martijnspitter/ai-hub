import { describe, expect, it } from "vitest";
import type { Artifact } from "@/features/designs";
import { toDiffRecord } from "../diff-record.mapper";

describe("toDiffRecord", () => {
	const artifact = {
		id: "art_2",
		name: "export retry",
		author: { id: "usr_hub", displayName: "Hub" },
		versions: ["art_1", "art_2"],
	} as unknown as Artifact;
	const document = {
		title: "Retry with capped backoff",
		source: { kind: "worktree", repo: "acme/web-app", worktree: null, pr: null },
		base: { ref: "main", sha: null },
		head: { ref: "agent/x", sha: null, dirty: true },
		stats: { files: 0, additions: 0, deletions: 0, collapsed: 0 },
		files: [],
		omitted: null,
	} as const;

	it("puts the document under its artifact's id and chain, and nothing before both are read", () => {
		expect(toDiffRecord(artifact, document)).toMatchObject({
			id: "art_2",
			author: "Hub",
			versions: ["art_1", "art_2"],
		});
		expect(toDiffRecord(undefined, document)).toBeUndefined();
		expect(toDiffRecord(artifact, undefined)).toBeUndefined();
	});

	it("takes the artifact's name for a diff with no title", () => {
		const untitled = { ...document, title: "" };
		expect(toDiffRecord(artifact, untitled)?.document.title).toBe("export retry");
	});
});
