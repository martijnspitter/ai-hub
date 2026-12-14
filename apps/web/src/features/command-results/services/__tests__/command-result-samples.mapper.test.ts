import { describe, expect, it } from "vitest";
import { commandResultSpecimens } from "../command-result-samples.mapper";

describe("commandResultSpecimens", () => {
	const specimens = () => commandResultSpecimens();

	it("shows the frame queued and running with its sections still empty, failed with its reason, superseded alone", () => {
		const frames = specimens().frames.results;
		expect(frames.map((r) => [r.frame.state, r.frame.stateLabel, r.sections.length])).toEqual([
			["queued", "Queued", 4],
			["running", "Running", 4],
			["failed", "Failed", 0],
			["superseded", "Superseded", 0],
		]);
		expect(
			frames[1]?.sections.every(
				(s) => s.elements.length === 0 && s.empty === "Waiting for the agent",
			),
		).toBe(true);
		expect(frames[2]?.frame.reason).toMatch(/gh isn't installed/);
		expect(frames[2]?.frame.actions.map((a) => a.label)).toEqual(["Run again"]);
		// The hub fills the frame: the command, its subject as a tag, and who asked.
		expect(frames[1]?.frame.command).toBe("/review");
		expect(frames[1]?.frame.subject?.reference.label).toBe("acme/web-app#812");
		expect(frames[1]?.frame.headline).toBeNull();
	});

	it("draws /standup in columns and stacked, stacked with what needs you first", () => {
		const [columns, stacked] = specimens().standup.variants;
		const ids = (variant: typeof columns) =>
			variant && (variant.layout.kind === "columns" || variant.layout.kind === "stacked")
				? [variant.layout.kind, ...variant.layout.sections.map((s) => s.id)]
				: [];
		expect(ids(columns)).toEqual(["columns", "yesterday", "today", "needs-you"]);
		expect(ids(stacked)).toEqual(["stacked", "needs-you", "yesterday", "today"]);
		expect(columns?.result.frame.headline).not.toBeNull();
	});

	it("draws /review as tabs opening on the changes, and findings first with each finding's own lines", () => {
		const [tabs, findings] = specimens().review.variants;
		expect(tabs?.result.frame.outcome?.label).toBe("Ready after small fixes");
		if (tabs?.layout.kind !== "tabs" || findings?.layout.kind !== "findings") {
			throw new Error("unexpected layouts");
		}
		expect(tabs.layout.tabs.map((tab) => tab.label)).toEqual([
			"Overview",
			"Diagrams",
			"Changes 2",
			"Findings 3",
		]);
		expect(tabs.layout.defaultTab).toBe("changes");
		// In the tabs' diffs, each finding sits on its line.
		const changes = tabs.layout.sections.find((s) => s.id === "changes");
		const onLines = changes?.elements.flatMap((e) =>
			e.kind === "diff"
				? e.diff.rows.flatMap((row) => row.findings.map((f) => `${f.key}@${row.newLine}`))
				: [],
		);
		expect(onLines).toEqual(["f1@42", "f2@6", "f3@7"]);
		// Findings first: one excerpt per group of findings close together, never the same lines twice.
		expect(
			findings.layout.excerpts.map((x) => [
				x.diff.path,
				x.diff.rows.flatMap((row) => row.findings.map((f) => f.key)),
			]),
		).toEqual([
			["apps/web/src/upload/queue.ts", ["f1"]],
			["apps/web/src/upload/retry.ts", ["f2", "f3"]],
		]);
		expect(findings.layout.changesLabel).toBe("All changes (2 files)");
	});
});
