import { describe, expect, it } from "vitest";
import { referenceTagSpecimens } from "../reference-tag-samples.mapper";

describe("referenceTagSpecimens", () => {
	const specimens = referenceTagSpecimens();

	it("draws three variants", () => {
		expect(specimens.variants.map((v) => v.variant)).toEqual(["chip", "split", "rail"]);
	});

	it("has every pull request state with every CI result, and no CI on an issue", () => {
		const pulls = specimens.groups.filter((group) => group.key.startsWith("pull-"));
		expect(pulls.map((group) => group.label)).toEqual([
			"Pull request · Open",
			"Pull request · Draft",
			"Pull request · Merged",
			"Pull request · Closed",
		]);
		for (const group of pulls) {
			expect(group.samples.map((s) => s.ci?.status ?? "none")).toEqual([
				"passed",
				"failed",
				"running",
				"none",
			]);
		}
		const issues = specimens.groups
			.filter((group) => group.key === "issue" || group.key === "linear")
			.flatMap((group) => group.samples);
		expect(issues.every((s) => s.ci === null)).toBe(true);
	});

	it("says CI in words for hover and screen readers, and short in the tag", () => {
		const failed = specimens.groups[0]?.samples[1]?.ci;
		expect(failed).toEqual({ status: "failed", label: "CI failed · 2 of 5", short: "2/5" });
	});

	it("gives each state its own glyph, and none to an unknown state", () => {
		const pullIcons = specimens.groups
			.filter((group) => group.key.startsWith("pull-"))
			.map((group) => group.samples[0]?.state?.icon);
		expect(new Set(pullIcons).size).toBe(4);
		const unknown = specimens.groups.find((group) => group.key === "unknown");
		expect(unknown?.samples.map((s) => [s.kind, s.state])).toEqual([
			["pull", null],
			["either", null],
		]);
	});

	it("links every sample, every key once", () => {
		const samples = specimens.groups.flatMap((group) => group.samples);
		expect(new Set(samples.map((s) => s.key)).size).toBe(samples.length);
		expect(samples.map((s) => s.reference.label)).toContain("ENG-1234");
		expect(samples.map((s) => s.reference.label)).toContain("acme/web-app#810");
	});
});
