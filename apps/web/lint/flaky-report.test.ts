import { describe, expect, it } from "vitest";
// @ts-expect-error plain .mjs script, no types
import { collectTests, slowest, summarize } from "../scripts/flaky-report.mjs";

const result = (status: string, duration = 0) => ({ status, duration });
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
		expect(markdown.split("### Slowest")[0]).not.toContain("passes");
	});

	it("is over budget only when flaky tests exceed it", () => {
		expect(summarize(report, 1).over).toBe(false);
		expect(summarize(report, 0).over).toBe(true);
	});

	it("lists the slowest tests, summing a retry's attempts, and the files that cost the most", () => {
		const timed = {
			suites: [
				{
					title: "a.spec.ts",
					file: "a.spec.ts",
					specs: [
						{
							title: "quick",
							file: "a.spec.ts",
							tests: [test("chromium", "expected", [result("passed", 100)])],
						},
						{
							title: "retried",
							file: "a.spec.ts",
							tests: [test("chromium", "flaky", [result("failed", 700), result("passed", 800)])],
						},
					],
				},
				{
					title: "b.spec.ts",
					file: "b.spec.ts",
					specs: [
						{
							title: "slow",
							file: "b.spec.ts",
							tests: [test("phone", "expected", [result("passed", 1200)])],
						},
					],
				},
			],
		};
		const { tests, files } = slowest(timed, 2);
		expect(tests.map((t: { title: string; ms: number }) => [t.title, t.ms])).toEqual([
			["retried", 1500],
			["slow", 1200],
		]);
		expect(
			files.map((f: { file: string; count: number; ms: number }) => [f.file, f.count, f.ms]),
		).toEqual([
			["a.spec.ts", 2, 1600],
			["b.spec.ts", 1, 1200],
		]);
		const { markdown } = summarize(timed, 5, 2);
		expect(markdown).toContain("### Slowest e2e tests");
		expect(markdown).toContain("| 1.5 | `a.spec.ts`: retried | chromium |");
		expect(markdown).toContain("| `b.spec.ts` | 1 | 1.2 |");
	});
});
