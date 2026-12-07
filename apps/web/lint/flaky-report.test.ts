import { describe, expect, it } from "vitest";
// @ts-expect-error plain .mjs script, no types
import { collectTests, summarize } from "../scripts/flaky-report.mjs";

const result = (status: string) => ({ status });
const test = (projectName: string, status: string, results: unknown[]) => ({
	projectName,
	status,
	results,
});
const report = {
	suites: [
		{
			title: "a.spec.ts",
			file: "a.spec.ts",
			specs: [
				{
					title: "passes",
					file: "a.spec.ts",
					tests: [test("chromium", "expected", [result("passed")])],
				},
				{
					title: "flakes",
					file: "a.spec.ts",
					tests: [test("chromium", "flaky", [result("failed"), result("passed")])],
				},
			],
			suites: [
				{
					title: "group",
					file: "a.spec.ts",
					specs: [
						{
							title: "fails",
							file: "a.spec.ts",
							tests: [test("phone", "unexpected", [result("failed"), result("failed")])],
						},
					],
				},
			],
		},
	],
};

describe("flaky-report", () => {
	it("collects every test with its status", () => {
		expect(
			collectTests(report).map((t: { title: string; status: string }) => [t.title, t.status]),
		).toEqual([
			["passes", "expected"],
			["flakes", "flaky"],
			["group › fails", "unexpected"],
		]);
	});

	it("lists only the flaky test, and counts the failed one apart", () => {
		const { markdown, flaky } = summarize(report, 5);
		expect(flaky).toHaveLength(1);
		expect(markdown).toContain("3 tests, 1 failed, **1 flaky**");
		expect(markdown).toContain("`a.spec.ts`: flakes | chromium | 2");
		expect(markdown).not.toContain("passes");
	});

	it("is over budget only when flaky tests exceed it", () => {
		expect(summarize(report, 1).over).toBe(false);
		expect(summarize(report, 0).over).toBe(true);
	});
});
