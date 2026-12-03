// Diagrams and charts in messages (#88, ADR-0026): ```mermaid and ```vega-lite fences render; invalid or remote ones
// fall back to code with a note; the libraries load only when a message has such a block.
import { expect, type Page, test } from "@playwright/test";
import {
	annasAgent,
	channel,
	message,
	mockChannels,
	mockChannelThreads,
	mockEventStream,
	mockServerInfo,
	mockSession,
	thread,
} from "./hub-mocks";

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
	await mockChannelThreads(
		page,
		dev,
		messages.map((root) => thread(root, 0, root.created_at)),
	);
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
	await expect(messages.nth(0)).toContainText("This diagram couldn't be drawn");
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
