// Reads Playwright's JSON report and lists the flaky tests (failed, then passed on retry): `retries: 1` turns them into
// green runs, so CI prints them in the job summary and fails once there are more than the budget (#473).
// Usage: node scripts/flaky-report.mjs [results.json]   (env: E2E_FLAKY_BUDGET, default 1; GITHUB_STEP_SUMMARY)
import { appendFileSync, readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";

export const defaultBudget = 1;

/** Every test of a Playwright JSON report with its outcome: "expected" | "unexpected" | "flaky" | "skipped". */
export function collectTests(report) {
	const tests = [];
	const walk = (suite, titles) => {
		const path =
			suite.title && !suite.file?.endsWith(suite.title) ? [...titles, suite.title] : titles;
		for (const spec of suite.specs ?? []) {
			for (const test of spec.tests ?? []) {
				tests.push({
					title: [...path, spec.title].join(" › "),
					file: spec.file ?? suite.file ?? "",
					project: test.projectName ?? "",
					status: test.status,
					attempts: (test.results ?? []).length,
					ms: (test.results ?? []).reduce((sum, r) => sum + (r.duration ?? 0), 0),
				});
			}
		}
		for (const child of suite.suites ?? []) walk(child, path);
	};
	for (const suite of report.suites ?? []) walk(suite, []);
	return tests;
}

/** The `count` slowest tests (every attempt counted) and the spec files by their tests' summed time, from a report. */
export function slowest(report, count = 20) {
	const tests = collectTests(report);
	const byFile = new Map();
	for (const test of tests) {
		const entry = byFile.get(test.file) ?? { file: test.file, count: 0, ms: 0 };
		entry.count += 1;
		entry.ms += test.ms;
		byFile.set(test.file, entry);
	}
	return {
		tests: [...tests].sort((a, b) => b.ms - a.ms).slice(0, count),
		files: [...byFile.values()].sort((a, b) => b.ms - a.ms).slice(0, count),
	};
}

const seconds = (ms) => (ms / 1000).toFixed(1);

/** The Markdown for the job summary, and whether the run is over budget. */
export function summarize(report, budget = defaultBudget, slowCount = 20) {
	const tests = collectTests(report);
	const flaky = tests.filter((test) => test.status === "flaky");
	const failed = tests.filter((test) => test.status === "unexpected");
	const over = flaky.length > budget;
	const lines = ["### Flaky e2e tests", ""];
	lines.push(
		`${tests.length} tests, ${failed.length} failed, **${flaky.length} flaky** (passed on retry; budget ${budget}).`,
		"",
	);
	if (flaky.length > 0) {
		lines.push("| Test | Project | Attempts |", "| --- | --- | --- |");
		for (const test of flaky) {
			lines.push(
				`| \`${test.file}\`: ${test.title.replaceAll("|", "\\|")} | ${test.project} | ${test.attempts} |`,
			);
		}
		lines.push("");
	}
	if (over) {
		lines.push(
			`More flaky tests than the budget of ${budget}: fix them (a fixed timeout? an unawaited state?) before merging.`,
			"",
		);
	}
	// Where the minutes go (#869): the run's budget is a sum of these, so the next over-budget run starts from this list.
	const { tests: slow, files } = slowest(report, slowCount);
	lines.push(
		"### Slowest e2e tests",
		"",
		"| Seconds | Test | Project |",
		"| --- | --- | --- |",
		...slow.map(
			(test) =>
				`| ${seconds(test.ms)} | \`${test.file}\`: ${test.title.replaceAll("|", "\\|")} | ${test.project} |`,
		),
		"",
		"| Spec file | Tests | Seconds (summed over workers) |",
		"| --- | --- | --- |",
		...files.map((file) => `| \`${file.file}\` | ${file.count} | ${seconds(file.ms)} |`),
		"",
	);
	return { markdown: lines.join("\n"), flaky, over };
}

function main() {
	const file = process.argv[2] ?? "test-results/results.json";
	const budget = Number(process.env.E2E_FLAKY_BUDGET ?? defaultBudget);
	const { markdown, flaky, over } = summarize(JSON.parse(readFileSync(file, "utf8")), budget);
	console.log(markdown);
	if (process.env.GITHUB_STEP_SUMMARY)
		appendFileSync(process.env.GITHUB_STEP_SUMMARY, `${markdown}\n`);
	if (over) {
		console.error(`error: ${flaky.length} flaky e2e tests, budget is ${budget}`);
		process.exit(1);
	}
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) main();
