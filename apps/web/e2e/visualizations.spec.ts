// Diagrams and charts in messages (#88, ADR-0026): ```mermaid and ```vega-lite fences render; invalid or remote ones
// fall back to code with a note; the libraries load only when a message has such a block.
import { expect, type Page, test } from "./fixtures";
import {
	annasAgent,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockEventStream,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";
import { inEachTheme, showTheme } from "./themes";

const dev = channel("dev");

const sequenceDiagram = [
	"Here is the flow:",
	"",
	"```mermaid",
	"sequenceDiagram",
	"    Anna->>Agent: start the issue",
	"    Agent-->>Anna: PR is up",
	"```",
].join("\n");

const barChart = [
	"PRs per lane:",
	"",
	"```vega-lite",
	JSON.stringify({
		data: {
			values: [
				{ lane: "daily", prs: 3 },
				{ lane: "cards", prs: 5 },
			],
		},
		mark: "bar",
		encoding: {
			x: { field: "lane", type: "nominal" },
			y: { field: "prs", type: "quantitative" },
		},
	}),
	"```",
].join("\n");

const invalidDiagram = ["```mermaid", "sequenceDiagram", "    Anna->>>>", "```"].join("\n");

const remoteChart = [
	"```vega-lite",
	JSON.stringify({ data: { url: "https://example.test/data.csv" }, mark: "bar" }),
	"```",
].join("\n");

const plainCode = ["```go", 'fmt.Println("hi")', "```"].join("\n");

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await mockChannels(page, [dev]);
});

const chat = (page: Page) => page.getByRole("list", { name: "Messages" }).first();

async function showMessages(page: Page, ...bodies: string[]) {
	const messages = bodies.map((body, i) =>
		message(`msg_${i}`, `msg_${i}`, annasAgent, body, `2026-12-01T10:0${i}:00Z`),
	);
	const threads = messages.map((root) => thread(root, 0, root.created_at));
	await mockChannelThreads(page, dev, threads);
	// A click on a diagram is a click on its row: it opens the thread (#552).
	for (const [i, found] of threads.entries()) {
		await mockThread(page, found, [messages[i] as (typeof messages)[number]]);
	}
	await page.goto("/channels/dev");
}

test("a Mermaid sequence diagram and a Vega-Lite bar chart render as SVG", async ({ page }) => {
	const remote: string[] = [];
	page.on("request", (request) => {
		if (new URL(request.url()).hostname !== "localhost") {
			remote.push(request.url());
		}
	});
	await showMessages(page, sequenceDiagram, barChart);

	const diagram = chat(page).locator('[data-visualization="mermaid"]');
	await expect(diagram).toHaveAttribute("data-state", "drawn");
	await expect(diagram.locator("svg")).toContainText("start the issue");
	const chart = chat(page).locator('[data-visualization="vega-lite"]');
	await expect(chart).toHaveAttribute("data-state", "drawn");
	await expect(chart.locator("svg .mark-rect path")).toHaveCount(2);
	await expect(chat(page).locator("pre")).toHaveCount(0);
	expect(remote).toEqual([]);
});

test("an invalid diagram and a chart with remote data show their code with a note", async ({
	page,
}) => {
	await showMessages(page, invalidDiagram, remoteChart, plainCode);

	const messages = chat(page).getByRole("article");
	await expect(messages.nth(0)).toContainText("This diagram has an error: ");
	await expect(messages.nth(0).locator("pre")).toContainText("Anna->>>>");
	await expect(messages.nth(0).locator("svg:not([data-avatar])")).toHaveCount(0);
	await expect(messages.nth(1)).toContainText("Charts use inline data only.");
	await expect(messages.nth(1).locator("pre")).toContainText("https://example.test/data.csv");
	await expect(messages.nth(2).locator("pre")).toContainText('fmt.Println("hi")');
	await expect(messages.nth(2).locator("[data-visualization]")).toHaveCount(0);
});

test("the libraries load only for messages that have a diagram or chart", async ({ page }) => {
	const chunks: string[] = [];
	page.on("request", (request) => {
		if (/(mermaid|vega)/.test(request.url())) {
			chunks.push(request.url());
		}
	});
	await showMessages(page, plainCode);
	await expect(chat(page).locator("pre")).toContainText('fmt.Println("hi")');
	expect(chunks).toEqual([]);
});

test("a diagram can't switch on HTML labels or loose security, or run scripts", async ({
	page,
}) => {
	const hostile = [
		"```mermaid",
		'%%{init: {"securityLevel": "loose", "htmlLabels": true, "flowchart": {"htmlLabels": true}}}%%',
		"flowchart LR",
		'    A["<img src=x onerror=window.pwned=true> Anna"] --> B[Agent]',
		"    click A call alert()",
		"```",
	].join("\n");
	await showMessages(page, hostile);

	const diagram = chat(page).locator('[data-visualization="mermaid"]');
	await expect(diagram).toHaveAttribute("data-state", "drawn");
	await expect(diagram.locator("svg")).toContainText("Agent");
	await expect(diagram.locator("foreignObject, img, script")).toHaveCount(0);
	await diagram.getByText("Anna").click();
	expect(await page.evaluate("globalThis.pwned")).toBeUndefined();
});

// Real diagrams from #dev (#266): subgraphs, quoted labels, <br/>, labelled and dotted edges; participants, notes, alt.
const loopbackFlowchart = [
	"```mermaid",
	"flowchart LR",
	'  subgraph mac["Your Mac"]',
	'    subgraph box["Isolated turn (woken by Bob\'s message)"]',
	'      A["pi / claude + hub CLI"]',
	"    end",
	'    H["hub-server :8080"]',
	'    P[("Postgres :55432<br/>user hub / pw hub")]',
	'    O["other local services<br/>dev servers, Docker, local LLM, …"]',
	"  end",
	'  A -- "nono: --open-port 8080 only" --> H',
	'  A -. "srt: allowLocalBinding opens ALL loopback ports" .-> P',
	'  A -. "srt" .-> O',
	'  A -- "srt" --> H',
	"```",
].join("\n");

const scopeAskSequence = [
	"```mermaid",
	"sequenceDiagram",
	"    autonumber",
	"    participant A as Anna's agent",
	"    participant H as Hub",
	"    actor B as Bob",
	"    A->>H: ask for scope (needs: write access to dev)",
	"    H-->>B: approval card",
	"    alt Bob approves",
	"        B->>H: approve",
	"        H-->>A: scope granted",
	"    else Bob declines",
	"        B->>H: decline",
	"        H-->>A: refused, with a hint",
	"    end",
	"    Note over A,H: the grant expires after the turn",
	"```",
].join("\n");

test("a diagram is redrawn in every theme, from dark to high contrast too (both dark)", async ({
	page,
}) => {
	await showMessages(page, sequenceDiagram);
	const diagram = chat(page).locator('[data-visualization="mermaid"]');
	const actorFill = () =>
		diagram
			.locator("rect.actor")
			.first()
			.evaluate((element) => getComputedStyle(element).fill);

	await showTheme(page, "dark");
	await expect(diagram).toHaveAttribute("data-state", "drawn");
	const dark = await actorFill();
	await showTheme(page, "high-contrast");
	await expect.poll(actorFill).not.toBe(dark);
});

test("real-world diagrams render as SVG, not the fallback (light, dark and high contrast)", async ({
	page,
}) => {
	const errors: string[] = [];
	page.on("console", (m) => m.type() === "error" && errors.push(m.text()));
	await showMessages(page, loopbackFlowchart, scopeAskSequence, sequenceDiagram);

	const diagrams = chat(page).locator('[data-visualization="mermaid"]');
	await expect(diagrams).toHaveCount(3);
	for (let i = 0; i < 3; i++) {
		await expect(diagrams.nth(i)).toHaveAttribute("data-state", "drawn");
		await expect(diagrams.nth(i).locator("svg")).toHaveCount(1);
	}
	await expect(diagrams.nth(0).locator("svg")).toContainText("Your Mac");
	await expect(diagrams.nth(0).locator("svg")).toContainText("ALL loopback");
	await expect(diagrams.nth(1).locator("svg")).toContainText("scope granted");
	await expect(chat(page).locator("pre")).toHaveCount(0);
	for (let i = 0; i < 3; i++) {
		await diagrams.nth(i).scrollIntoViewIfNeeded();
		await inEachTheme(page, (theme) =>
			diagrams.nth(i).screenshot({ path: `test-results/266-diagram-${i}-${theme}.png` }),
		);
	}
	expect(errors).toEqual([]);
});

test("a diagram that can't be drawn says why, above its code, and is logged", async ({ page }) => {
	const logged: string[] = [];
	page.on("console", (m) => m.type() === "error" && logged.push(m.text()));
	await showMessages(
		page,
		loopbackFlowchart.replace("flowchart LR", "flowchart LR\n  A --> ((( broken"),
	);

	const note = chat(page).getByRole("article").first();
	await expect(note).toContainText("This diagram has an error: ");
	await expect(note).toContainText(/Parse error|Syntax error|Lexical error/i);
	await expect(note.locator("pre")).toContainText("subgraph mac");
	await expect.poll(() => logged.join("\n")).toContain("block couldn't be drawn");
});

test("a diagram whose Mermaid chunk can't load says so instead of failing silently", async ({
	page,
}) => {
	await page.route(/mermaid-renderer.*\.js/, (route) => route.abort());
	await showMessages(page, sequenceDiagram);

	const note = chat(page).getByRole("article").first();
	await expect(note).toContainText("This diagram has an error: ");
	await expect(note.locator("pre")).toContainText("sequenceDiagram");
});
