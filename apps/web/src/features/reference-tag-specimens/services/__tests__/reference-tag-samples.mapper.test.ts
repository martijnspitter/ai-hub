import { describe, expect, it } from "vitest";
import { referenceTagSpecimens } from "../reference-tag-samples.mapper";

describe("referenceTagSpecimens", () => {
	const specimens = referenceTagSpecimens();
	const samplesOf = (key: string) =>
		specimens.groups.filter((group) => group.key.startsWith(key)).flatMap((group) => group.samples);

	it("has every pull request state with every CI result, each a split tag", () => {
		const pulls = specimens.groups.filter((group) => group.key.startsWith("pull-"));
		expect(pulls.map((group) => group.label)).toEqual([
			"Pull request · Open",
			"Pull request · Draft",
			"Pull request · Merged",
			"Pull request · Closed",
		]);
		for (const group of pulls) {
			expect(group.samples.map((s) => s.tag.kind)).toEqual(["pull", "pull", "pull", "pull"]);
			expect(group.samples.map((s) => s.tag.ci?.status ?? "none")).toEqual([
				"passed",
				"failed",
				"running",
				"none",
			]);
		}
	});

	it("has a GitHub issue's states and statuses and a Linear issue's statuses, each a rail without CI", () => {
		const issues = [...samplesOf("issue"), ...samplesOf("linear")];
		expect(issues.map((s) => [s.tag.state?.label, s.tag.state?.tone])).toEqual([
			["Open", "success"],
			["Closed", "neutral"],
			["Backlog", "neutral"],
			["Todo", "neutral"],
			["In progress", "accent"],
			["Done", "success"],
			["Not planned", "neutral"],
			["Duplicate", "neutral"],
			["Todo", "neutral"],
			["In progress", "accent"],
			["Done", "success"],
			["Canceled", "neutral"],
		]);
		expect(issues.every((s) => s.tag.kind === "issue" && s.tag.ci === null)).toBe(true);
	});

	it("says CI in words for hover and screen readers, and short in the tag", () => {
		expect(specimens.groups[0]?.samples[1]?.tag.ci).toEqual({
			status: "failed",
			label: "CI failed · 2 of 5",
			short: "2/5",
		});
	});

	it("draws an unknown state as the tag without its state", () => {
		expect(samplesOf("unknown").map((s) => [s.tag.kind, s.tag.state])).toEqual([
			["pull", null],
			["either", null],
		]);
	});

	it("has a pull request of a repo whose name is too long, labelled by the name and the number", () => {
		expect(samplesOf("long").map((s) => s.tag.label)).toEqual([
			{ repo: "web-app-with-a-long-name", number: expect.stringMatching(/^#\d+$/) },
		]);
	});

	it("links every sample, every key once", () => {
		const samples = specimens.groups.flatMap((group) => group.samples);
		expect(new Set(samples.map((s) => s.key)).size).toBe(samples.length);
		expect(samples.map((s) => s.reference.label)).toContain("ENG-1234");
		expect(samples.map((s) => s.reference.label)).toContain("acme/web-app#810");
	});

	it("has the states without a title, so a state's look stands alone", () => {
		const samples = specimens.groups.flatMap((group) => group.samples);
		expect(samples.every((s) => s.tag.title === null)).toBe(true);
	});

	describe("titles (#835)", () => {
		const { titles } = specimens;
		const group = (key: string) =>
			titles.groups.find((g) => g.key === `title-${key}`)?.samples ?? [];

		it("has a long title, a short one, none, a withheld one and a long repo with a long title", () => {
			expect(titles.groups.map((g) => g.key)).toEqual([
				"title-long",
				"title-short",
				"title-none",
				"title-withheld",
				"title-long-repo",
			]);
		});

		it("gives a long title to a pull request, an issue and a Linear issue, and a short one that fits", () => {
			for (const sample of group("long")) {
				expect(sample.tag.title?.length).toBeGreaterThan(60);
			}
			expect(group("long").map((s) => s.tag.kind)).toEqual(["pull", "issue", "issue"]);
			for (const sample of group("short")) {
				expect(sample.tag.title?.length).toBeLessThan(25);
			}
		});

		it("leaves the tag as it was without a title, and when the title was withheld, whatever the item carries", () => {
			for (const sample of [...group("none"), ...group("withheld")]) {
				expect(sample.tag.title).toBeNull();
				// The name is the item and its kind alone: nothing between the item and the first comma.
				expect(sample.tag.name).toMatch(/^\S+, /);
			}
			expect(group("withheld")).toHaveLength(2);
		});

		it("keeps every key once across the page", () => {
			const samples = [...specimens.groups, ...titles.groups].flatMap((g) => g.samples);
			expect(new Set(samples.map((s) => s.key)).size).toBe(samples.length);
		});
	});
});
