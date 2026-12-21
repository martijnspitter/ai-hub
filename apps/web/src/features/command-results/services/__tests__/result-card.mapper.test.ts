import { describe, expect, it } from "vitest";
import type {
	ResultCardData,
	ResultElement,
	ResultSection,
} from "../../types/command-result.types";
import { toPendingResult, toResultCard } from "../result-card.mapper";
import { parseResultCard } from "../result-data.mapper";
import { fence, toResultMarkdown } from "../result-markdown.mapper";

/** A `/review` answer as the hub attaches it (`command_result@1`), the spec's example grown a little. */
function reviewCard(
	fields: Partial<Record<keyof ResultCardData["frame"], unknown>> = {},
	outcome = "ready after small fixes",
) {
	return {
		frame: {
			invocation_id: "cmi_01jd7k6n9fexbr5q2w8y3zt4hn",
			extension_id: "hub",
			extension_version: "0.4.0",
			command_id: "review",
			command_title: "Review a pull request",
			invoker: { id: "usr_anna", handle: "anna", display_name: "Anna" },
			agent: { id: "agt_anna", handle: "anna/agent", display_name: "Anna's agent" },
			args: { pr: "acme/web-app#812" },
			references: [
				{
					kind: "pull_request",
					label: "acme/web-app#812",
					url: "https://github.com/acme/web-app/pull/812",
					state: "open",
					title: "Retry failed uploads",
				},
			],
			state: "done",
			layout: "tabs",
			answered_at: "2026-12-15T17:20:00Z",
			...fields,
		},
		headline: "Retries uploads with backoff; the retry count never resets.",
		outcome,
		sections: [
			{
				id: "overview",
				title: "Overview",
				elements: [
					{ kind: "text", body: "Failed uploads are retried up to three times." },
					{
						kind: "facts",
						title: "In numbers",
						rows: [
							{ label: "Files", value: "2" },
							{
								label: "CI",
								value: "passed",
								link: "https://github.com/acme/web-app/actions/runs/1",
							},
						],
					},
				],
			},
			{
				id: "diagrams",
				title: "Diagrams",
				elements: [
					{ kind: "diagram", caption: "After the change", source: "graph TD\n  A --> B" },
					{ kind: "diagram", language: "vega-lite", caption: "Retries", source: "{}" },
				],
			},
			{
				id: "changes",
				title: "Changes",
				elements: [
					{
						kind: "diff",
						path: "apps/web/src/upload/queue.ts",
						hunks: [
							"@@ -40,3 +40,5 @@ export class UploadQueue {\n-    if (!result.ok) {\n+    const attempts = this.attempts.get(upload.id) ?? 0;\n+    if (!result.ok && attempts < maxAttempts) {\n+      return this.retry(upload);\n     }",
							"@@ -90,1 +92,1 @@\n-  done()\n+  finish()",
						],
					},
					{
						kind: "code",
						path: "apps/web/src/upload/retry.ts",
						start_line: 3,
						language: "typescript",
						code: "export const maxAttempts = 3;",
					},
					{ kind: "chart", spec: "a kind a newer hub adds" },
				],
			},
			{
				id: "findings",
				title: "Findings",
				elements: [
					{
						kind: "finding",
						severity: "high",
						path: "apps/web/src/upload/queue.ts",
						line: 41,
						title: "The retry count never resets",
						note: "A finished upload keeps its attempts.",
						excerpt: { start_line: 41, language: "typescript", code: "const attempts = 0;" },
					},
				],
			},
		],
	} as unknown as ResultCardData;
}

/** A `/standup` answer in columns, still running. */
function standupCard() {
	return {
		frame: {
			invocation_id: "cmi_01jd7k6n9fexbr5q2w8y3zt4hp",
			extension_id: "hub",
			command_id: "standup",
			command_title: "Write my standup",
			invoker: { id: "usr_anna", handle: "anna", display_name: "Anna" },
			agent: { id: "agt_anna", handle: "anna/agent", display_name: "Anna's agent" },
			state: "running",
			layout: "columns",
			answered_at: "2026-12-15T09:05:00Z",
		},
		headline: "Two pull requests merged; the upload retries are next.",
		sections: [
			{
				id: "yesterday",
				title: "Yesterday",
				elements: [
					{
						kind: "list",
						rows: [
							{ text: "Login redirect fixed", reference: "acme/web-app#812", state: "merged" },
							{
								text: "Answered Bob",
								reference: "msg_01jd7k6n9fexbr5q2w8y3zt4hq",
								state: "answered",
							},
							{ text: "Read the logs" },
						],
					},
				],
			},
			{ id: "today", title: "Today", elements: [] },
			{ id: "needs-you", title: "Needs you", elements: [] },
		],
	} as unknown as ResultCardData;
}

const card = (data = reviewCard(), options = { superseded: false, narrow: false }) => {
	const parsed = parseResultCard(data);
	if (!parsed) {
		throw new Error("the fixture doesn't parse");
	}
	return toResultCard(parsed, "msg_result", options);
};

const section = (sections: readonly ResultSection[], id: string) => {
	const found = sections.find((s) => s.id === id);
	if (!found) {
		throw new Error(`no section ${id}`);
	}
	return found;
};

const kinds = (elements: readonly ResultElement[]) => elements.map((e) => e.kind);

describe("toResultCard", () => {
	it("fills the frame from the hub's part: the command and its version, who asked, the agent, the subject, the state", () => {
		const { frame } = card().result;
		expect(frame).toMatchObject({
			command: "/review",
			title: "Review a pull request",
			version: "hub 0.4.0",
			state: "done",
			stateLabel: "Done",
			headline: "Retries uploads with backoff; the retry count never resets.",
			outcome: { label: "ready after small fixes" },
			reason: null,
		});
		expect(frame.meta).toMatch(/^Asked by Anna · Anna's agent answered · /);
		expect(frame.subjects.map((s) => [s.reference.label, s.tag.kind, s.tag.state?.label])).toEqual([
			["acme/web-app#812", "pull", "Open"],
		]);
		expect(frame.actions.map((a) => a.key)).toEqual(["copy", "runAgain"]);
	});

	it("puts the subject's title in its tag (#835), whole in the name", () => {
		const { frame } = card().result;
		expect(frame.subjects[0]?.tag).toMatchObject({
			title: "Retry failed uploads",
			name: "acme/web-app#812 Retry failed uploads, pull request on GitHub",
		});
	});

	it("draws /review in tabs, the sections in the declared order, an element a newer hub adds left out", () => {
		const { layout, result } = card();
		if (layout.kind !== "tabs") {
			throw new Error(`unexpected layout ${layout.kind}`);
		}
		expect(layout.tabs.map((t) => t.label)).toEqual([
			"Overview",
			"Diagrams",
			"Changes",
			"Findings 1",
		]);
		expect(layout.defaultTab).toBe("overview");
		expect(kinds(section(result.sections, "changes").elements)).toEqual(["diff", "code"]);
		expect(kinds(section(result.sections, "overview").elements)).toEqual(["text", "facts"]);
	});

	it("puts each finding under its line in the diff, numbers each hunk on its own, and gives a hunk its quote", () => {
		const diff = section(card().result.sections, "changes").elements[0];
		if (diff?.kind !== "diff") {
			throw new Error("no diff");
		}
		expect(diff.diff.counts).toBe("+4 −2");
		expect(diff.diff.rows.flatMap((r) => r.findings.map((f) => `${f.title}@${r.newLine}`))).toEqual(
			["The retry count never resets@41"],
		);
		expect(diff.diff.rows.filter((r) => r.kind === "hunk").map((r) => r.quote)).toEqual([
			expect.stringMatching(/^`apps\/web\/src\/upload\/queue.ts`\n\n```diff\n@@ -40,3/),
			expect.stringMatching(
				/^`apps\/web\/src\/upload\/queue.ts`\n\n```diff\n@@ -90,1 \+92,1 @@\n- {2}done\(\)\n\+ {2}finish\(\)\n```$/,
			),
		]);
		expect(diff.diff.rows.find((r) => r.text === "  finish()")?.newLine).toBe(92);
	});

	it("maps a finding with its severity, location, excerpt and quote; code and diagrams as fenced blocks", () => {
		const { sections } = card().result;
		const finding = section(sections, "findings").elements[0];
		expect(finding).toMatchObject({
			kind: "finding",
			finding: {
				severity: "high",
				severityLabel: "High",
				severityTone: "danger",
				location: "apps/web/src/upload/queue.ts:41",
				excerpt: "```typescript\nconst attempts = 0;\n```",
			},
		});
		if (finding?.kind === "finding") {
			expect(finding.finding.quote).toBe(
				"**High · `apps/web/src/upload/queue.ts:41`** The retry count never resets\n\nA finished upload keeps its attempts.\n\n```typescript\nconst attempts = 0;\n```",
			);
		}
		expect(section(sections, "changes").elements[1]).toMatchObject({
			kind: "code",
			location: "apps/web/src/upload/retry.ts:3",
			body: "```typescript\nexport const maxAttempts = 3;\n```",
		});
		expect(
			section(sections, "diagrams").elements.map((e) => (e.kind === "diagram" ? e.body : "")),
		).toEqual(["```mermaid\ngraph TD\n  A --> B\n```", "```vega-lite\n{}\n```"]);
		expect(section(sections, "overview").elements[1]).toMatchObject({
			kind: "facts",
			title: "In numbers",
			facts: [
				{ label: "Files", value: "2", link: null },
				{ label: "CI", value: "passed", link: "https://github.com/acme/web-app/actions/runs/1" },
			],
		});
	});

	it("draws /standup in columns while it runs: rows with their tags, empty sections waiting for the agent", () => {
		const { layout, result } = card(standupCard());
		expect(layout.kind).toBe("columns");
		expect(result.frame).toMatchObject({
			state: "running",
			stateLabel: "Running",
			version: null,
			outcome: null,
		});
		expect(result.frame.meta).toMatch(/^Asked by Anna · Anna's agent is answering · /);
		expect(result.frame.actions.map((a) => a.key)).toEqual(["copy"]);
		const yesterday = section(result.sections, "yesterday");
		expect(yesterday.count).toBe("3");
		const list = yesterday.elements[0];
		if (list?.kind !== "list") {
			throw new Error("no list");
		}
		expect(list.rows.map((r) => [r.text, r.reference?.reference.label ?? null, r.note])).toEqual([
			["Login redirect fixed", "acme/web-app#812", "merged"],
			["Answered Bob", null, "msg_01jd7k6n9fexbr5q2w8y3zt4hq · answered"],
			["Read the logs", null, null],
		]);
		expect(section(result.sections, "today")).toMatchObject({
			elements: [],
			empty: "Waiting for the agent",
		});
	});

	it("stacks the sections on a phone, and for a layout a newer hub adds", () => {
		expect(card(reviewCard(), { superseded: false, narrow: true }).layout.kind).toBe("sections");
		expect(card(reviewCard({ layout: "grid" })).layout.kind).toBe("sections");
		expect(card(reviewCard({ layout: "sections" })).layout.kind).toBe("sections");
	});

	it("says superseded, still offering the copy; failed shows the reason and Run again", () => {
		const superseded = card(reviewCard(), { superseded: true, narrow: false }).result.frame;
		expect([superseded.state, superseded.stateLabel, superseded.actions.map((a) => a.key)]).toEqual(
			["superseded", "Superseded", ["copy"]],
		);
		const failed = card(reviewCard({ state: "failed", reason: "the turn timed out" })).result.frame;
		expect([failed.state, failed.reason, failed.actions.map((a) => a.key)]).toEqual([
			"failed",
			"the turn timed out",
			["copy", "runAgain"],
		]);
		expect(card(reviewCard({ state: "archived" })).result.frame.state).toBe("done");
	});

	it("keeps what Run again needs: the invocation, the command, the arguments", () => {
		expect(card().run).toEqual({
			invocationId: "cmi_01jd7k6n9fexbr5q2w8y3zt4hn",
			extensionId: "hub",
			commandId: "review",
			args: { pr: "acme/web-app#812" },
		});
	});
});

describe("toPendingResult", () => {
	const pending = (state: "queued" | "running" | "failed") =>
		toPendingResult({
			invocationId: "cmi_1",
			commandId: "review",
			commandTitle: "Review a pull request",
			state,
			meta: "For your agent",
			reason: state === "failed" ? "gh isn't installed" : "",
			references: [
				{
					kind: "pull_request",
					label: "acme/web-app#812",
					url: "https://github.com/acme/web-app/pull/812",
					state: "open",
				},
			],
			sections: [
				{ id: "overview", title: "Overview" },
				{ id: "findings", title: "Findings" },
			],
		});

	it("shows queued and running with the declared sections, empty; nothing to do yet", () => {
		for (const state of ["queued", "running"] as const) {
			const result = pending(state);
			expect(result.frame).toMatchObject({
				state,
				headline: null,
				outcome: null,
				reason: null,
				actions: [],
			});
			expect(result.sections.map((s) => [s.title, s.elements.length, s.empty])).toEqual([
				["Overview", 0, "Waiting for the agent"],
				["Findings", 0, "Waiting for the agent"],
			]);
			expect(result.frame.subjects.map((s) => s.reference.label)).toEqual(["acme/web-app#812"]);
		}
	});

	it("shows failed with its reason and Run again, no sections", () => {
		const result = pending("failed");
		expect(result.frame).toMatchObject({ state: "failed", reason: "gh isn't installed" });
		expect(result.frame.actions.map((a) => a.key)).toEqual(["runAgain"]);
		expect(result.sections).toEqual([]);
	});
});

describe("parseResultCard", () => {
	it("takes the spec's shape, and leaves out an element of a kind or shape it doesn't know", () => {
		const parsed = parseResultCard(reviewCard());
		expect(parsed?.frame.command_id).toBe("review");
		expect(parsed?.sections.find((s) => s.id === "changes")?.elements.map((e) => e.kind)).toEqual([
			"diff",
			"code",
		]);
		const broken = reviewCard();
		const finding = broken.sections[3]?.elements[0] as unknown as Record<string, unknown>;
		finding.severity = "critical";
		expect(parseResultCard(broken)?.sections[3]?.elements).toEqual([]);
	});

	it("draws nothing for a frame or sections it can't read (the headline in the body stands for it)", () => {
		expect(parseResultCard(null)).toBeNull();
		expect(parseResultCard({ ...reviewCard(), sections: "none" })).toBeNull();
		expect(
			parseResultCard({ ...reviewCard(), frame: { ...reviewCard().frame, invoker: "Anna" } }),
		).toBeNull();
		expect(parseResultCard({ ...reviewCard(), sections: [{ id: "x", elements: [] }] })).toBeNull();
	});
});

describe("toResultMarkdown", () => {
	it("writes the frame, the headline, then every section under its title with its elements in Markdown", () => {
		const md = toResultMarkdown(reviewCard(), false);
		expect(
			md.startsWith(
				"**/review** · Review a pull request · Done · ready after small fixes\n\nAsked by Anna · Anna's agent answered · acme/web-app#812\n\nRetries uploads with backoff; the retry count never resets.\n\n## Overview\n\nFailed uploads are retried up to three times.\n\n**In numbers**\n- Files: 2\n- CI: [passed](https://github.com/acme/web-app/actions/runs/1)\n\n## Diagrams\n\n_After the change_\n\n```mermaid\ngraph TD\n  A --> B\n```",
			),
		).toBe(true);
		expect(md).toContain(
			"## Changes\n\n`apps/web/src/upload/queue.ts`\n\n```diff\n@@ -40,3 +40,5 @@",
		);
		expect(md).toContain(
			"`apps/web/src/upload/retry.ts:3`\n\n```typescript\nexport const maxAttempts = 3;\n```",
		);
		expect(md).toContain(
			"## Findings\n\n**High · `apps/web/src/upload/queue.ts:41`** The retry count never resets",
		);
	});

	it("says superseded or failed with the reason, lists rows and empty sections", () => {
		expect(toResultMarkdown(reviewCard(), true)).toMatch(
			/^\*\*\/review\*\* · Review a pull request · Superseded/,
		);
		expect(
			toResultMarkdown(reviewCard({ state: "failed", reason: "the turn timed out" }), false),
		).toContain("Failed: the turn timed out");
		const standup = toResultMarkdown(standupCard(), false);
		expect(standup).toContain(
			"## Yesterday\n\n- Login redirect fixed (acme/web-app#812, merged)\n- Answered Bob (msg_01jd7k6n9fexbr5q2w8y3zt4hq, answered)\n- Read the logs",
		);
		expect(standup).toContain("## Today\n\n_Nothing_");
	});
});

describe("fence", () => {
	it("uses a fence longer than any run of backticks in the lines", () => {
		expect(fence("md", "a ``` b")).toBe("````md\na ``` b\n````");
	});
});
