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
		expect(frames[1]?.frame.subjects[0]?.reference.label).toBe("acme/web-app#812");
		expect(frames[1]?.frame.headline).toBeNull();
	});

	it("draws /standup in columns: Yesterday, Today, Needs you", () => {
		const [columns, ...rest] = specimens().standup.variants;
		expect(rest).toEqual([]);
		if (columns?.layout.kind !== "columns") {
			throw new Error("unexpected layout");
		}
		expect(columns.layout.sections.map((s) => [s.id, s.count])).toEqual([
			["yesterday", "3"],
			["today", "3"],
			["needs-you", "2"],
		]);
		expect(columns.result.frame.headline).not.toBeNull();
	});

	it("draws /review as tabs opening on the changes, each finding on its line", () => {
		const [tabs, ...rest] = specimens().review.variants;
		expect(rest).toEqual([]);
		expect(tabs?.result.frame.outcome?.label).toBe("Ready after small fixes");
		if (tabs?.layout.kind !== "tabs") {
			throw new Error("unexpected layout");
		}
		expect(tabs.layout.tabs.map((tab) => tab.label)).toEqual([
			"Overview",
			"Diagrams",
			"Changes 2",
			"Findings 3",
		]);
		expect(tabs.layout.defaultTab).toBe("changes");
		const changes = tabs.layout.sections.find((s) => s.id === "changes");
		const onLines = changes?.elements.flatMap((e) =>
			e.kind === "diff"
				? e.diff.rows.flatMap((row) => row.findings.map((f) => `${f.key}@${row.newLine}`))
				: [],
		);
		expect(onLines).toEqual(["f1@42", "f2@6", "f3@7"]);
	});
});
