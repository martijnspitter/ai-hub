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
				});
			}
		}
		for (const child of suite.suites ?? []) walk(child, path);
	};
	for (const suite of report.suites ?? []) walk(suite, []);
	return tests;
}

/** The Markdown for the job summary, and whether the run is over budget. */
export function summarize(report, budget = defaultBudget) {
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
