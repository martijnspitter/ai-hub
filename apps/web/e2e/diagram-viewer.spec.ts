// The full-screen viewer of a diagram or chart (#551): expand, fit, zoom and pan by the viewBox, close, copy, download,
// the three themes and a phone. Every /v1 call is mocked; the diagrams are real ones (#266) and a Vega-Lite chart.
import { expect, type Locator, type Page, test } from "./fixtures";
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

const dev = channel("dev");

// A real diagram from #dev (#266): subgraphs, quoted labels, <br/>, labelled and dotted edges. Wide, so it needs zoom.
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
const loopbackSource = loopbackFlowchart.split("\n").slice(1, -1).join("\n");

const chartSpec = JSON.stringify({
	title: "PRs per lane",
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
});
const barChart = ["PRs per lane:", "", "```vega-lite", chartSpec, "```"].join("\n");

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await mockChannels(page, [dev]);
});

async function showMessage(page: Page, body: string) {
	const root = message("msg_0", "msg_0", annasAgent, body, "2026-12-01T10:00:00Z");
	const found = thread(root, 0, root.created_at);
	await mockChannelThreads(page, dev, [found]);
	await mockThread(page, found, [root]);
	await page.goto("/channels/dev");
	await expect(page.locator("[data-visualization][data-state='drawn']")).toBeVisible();
}

const viewer = (page: Page) => page.getByRole("dialog", { name: /^(Diagram|Chart)$/ });
const stage = (page: Page) => viewer(page).getByRole("application");
const shownSvg = (page: Page) => stage(page).locator("svg").first();

interface Box {
	x: number;
	y: number;
	width: number;
	height: number;
}

async function viewBoxOf(svg: Locator): Promise<Box> {
	const [x = 0, y = 0, width = 0, height = 0] = ((await svg.getAttribute("viewBox")) ?? "")
		.split(" ")
		.map(Number);
	return { x, y, width, height };
}

/** The viewer's area in pixels and how many pixels a unit of the drawing is (width of the area / width of the viewBox). */
async function scaleOf(page: Page): Promise<number> {
	const width = (await stage(page).boundingBox())?.width ?? 0;
	return width / (await viewBoxOf(shownSvg(page))).width;
}

async function expand(page: Page, name: "Expand diagram" | "Expand chart") {
	const figure = page.locator("figure").filter({ has: page.locator("[data-visualization]") });
	await figure.hover();
	await figure.getByRole("button", { name }).click();
}

test("the expand button opens the viewer fitted to the screen, and doesn't open the thread", async ({
	page,
}) => {
	await showMessage(page, loopbackFlowchart);
	const inline = page.locator('[data-visualization="mermaid"] svg');
	const home = await viewBoxOf(inline);

	await expand(page, "Expand diagram");
	await expect(viewer(page)).toBeVisible();
	// A click on the expand button is not a click on the thread's row (#552).
	expect(new URL(page.url()).pathname).toBe("/channels/dev");
	await expect(shownSvg(page)).toContainText("Your Mac");

	// Fit: the whole drawing is in view, as large as the screen allows, and the percentage says so.
	await expect.poll(() => viewBoxOf(shownSvg(page)).then((box) => box.width > 0)).toBe(true);
	const area = (await stage(page).boundingBox()) ?? { width: 0, height: 0 };
	const fit = Math.min(area.width / home.width, area.height / home.height);
	expect(await scaleOf(page)).toBeCloseTo(fit, 2);
	const box = await viewBoxOf(shownSvg(page));
	expect(box.x).toBeLessThanOrEqual(home.x + 0.01);
	expect(box.x + box.width).toBeGreaterThanOrEqual(home.x + home.width - 0.01);
	expect(box.y).toBeLessThanOrEqual(home.y + 0.01);
	expect(box.y + box.height).toBeGreaterThanOrEqual(home.y + home.height - 0.01);
	await expect(viewer(page).getByRole("status", { name: "Zoom" })).toHaveText(
		`${Math.round(fit * 100)}%`,
	);
});

test("+, -, 0, 1 and the wheel change the viewBox, never the page's zoom", async ({ page }) => {
	await showMessage(page, loopbackFlowchart);
	await expand(page, "Expand diagram");
	await expect(shownSvg(page)).toContainText("Your Mac");
	await expect(stage(page)).toBeFocused();
	await expect(stage(page)).toHaveAttribute("data-ready", "true");
	const fitted = await viewBoxOf(shownSvg(page));
	const zoom = viewer(page).getByRole("status", { name: "Zoom" });
	const percent = async () => Number.parseInt((await zoom.textContent()) ?? "0", 10);
	const fitPercent = await percent();

	await page.keyboard.press("+");
	await expect.poll(async () => (await viewBoxOf(shownSvg(page))).width).toBeLessThan(fitted.width);
	const closer = await viewBoxOf(shownSvg(page));
	expect(closer.width).toBeCloseTo(fitted.width / 1.25, 1);
	expect(await percent()).toBeGreaterThan(fitPercent);

	await page.keyboard.press("-");
	await expect
		.poll(async () => (await viewBoxOf(shownSvg(page))).width)
		.toBeCloseTo(fitted.width, 1);

	await page.keyboard.press("1");
	await expect.poll(() => scaleOf(page)).toBeCloseTo(1, 2);
	await expect(zoom).toHaveText("100%");

	// The arrows pan: the view moves the way the arrow points, the zoom stays.
	const before = await viewBoxOf(shownSvg(page));
	await page.keyboard.press("ArrowRight");
	await expect.poll(async () => (await viewBoxOf(shownSvg(page))).x).toBeGreaterThan(before.x);
	expect((await viewBoxOf(shownSvg(page))).width).toBeCloseTo(before.width, 5);

	await page.keyboard.press("0");
	await expect
		.poll(async () => (await viewBoxOf(shownSvg(page))).width)
		.toBeCloseTo(fitted.width, 1);

	// The wheel zooms around the pointer.
	const area = (await stage(page).boundingBox()) ?? { x: 0, y: 0, width: 0, height: 0 };
	await page.mouse.move(area.x + area.width / 2, area.y + area.height / 2);
	await page.mouse.wheel(0, -400);
	await expect.poll(async () => (await viewBoxOf(shownSvg(page))).width).toBeLessThan(fitted.width);

	// 800% at most.
	for (let i = 0; i < 30; i++) {
		await page.keyboard.press("+");
	}
	await expect(zoom).toHaveText("800%");

	// The browser's own zoom and scroll were never touched.
	expect(
		await page.evaluate(() => ({
			scale: window.visualViewport?.scale,
			scrollY: window.scrollY,
			devicePixelRatio: window.devicePixelRatio,
		})),
	).toMatchObject({ scale: 1, scrollY: 0 });
});

test("dragging pans the drawing", async ({ page }) => {
	await showMessage(page, loopbackFlowchart);
	await expand(page, "Expand diagram");
	await expect(stage(page)).toHaveAttribute("data-ready", "true");
	await page.keyboard.press("1");
	await expect.poll(() => scaleOf(page)).toBeCloseTo(1, 2);
	const before = await viewBoxOf(shownSvg(page));
	const area = (await stage(page).boundingBox()) ?? { x: 0, y: 0, width: 0, height: 0 };
	await page.mouse.move(area.x + 200, area.y + 200);
	await page.mouse.down();
	await page.mouse.move(area.x + 300, area.y + 240, { steps: 4 });
	await page.mouse.up();
	await expect.poll(async () => (await viewBoxOf(shownSvg(page))).x).toBeCloseTo(before.x - 100, 0);
	expect((await viewBoxOf(shownSvg(page))).y).toBeCloseTo(before.y - 40, 0);
});

test("Esc closes the viewer and focus returns to the expand button", async ({ page }) => {
	await showMessage(page, loopbackFlowchart);
	await expand(page, "Expand diagram");
	await expect(viewer(page)).toBeVisible();
	await page.keyboard.press("Escape");
	await expect(viewer(page)).toBeHidden();
	await expect(page.getByRole("button", { name: "Expand diagram" })).toBeFocused();
});

test("the viewer is a labelled modal dialog and keeps focus inside", async ({ page }) => {
	await showMessage(page, loopbackFlowchart);
	await expand(page, "Expand diagram");
	const dialog = viewer(page);
	await expect(dialog).toBeVisible();
	await expect(dialog).toHaveAttribute("role", "dialog");
	// The page behind is inert: only the dialog's controls are reachable by Tab, however often it is pressed.
	for (let i = 0; i < 14; i++) {
		await page.keyboard.press("Tab");
		await expect
			.poll(() => dialog.evaluate((element) => element.contains(document.activeElement)))
			.toBe(true);
	}
	for (const name of [
		"Zoom out",
		"Zoom in",
		"Fit to screen",
		"Actual size",
		"Copy source",
		"Download SVG",
		"Download PNG",
		"Close",
	]) {
		await expect(dialog.getByRole("button", { name })).toBeVisible();
	}
	await dialog.getByRole("button", { name: "Close" }).click();
	await expect(dialog).toBeHidden();
});

test("the expand button is a command: shift+f expands the block under the pointer, ⌘K lists it", async ({
	page,
}) => {
	await showMessage(page, loopbackFlowchart);
	await page.locator('[data-visualization="mermaid"]').hover();
	await page.keyboard.press("Shift+F");
	await expect(viewer(page)).toBeVisible();
	expect(new URL(page.url()).pathname).toBe("/channels/dev");
	await page.keyboard.press("Escape");
	await expect(viewer(page)).toBeHidden();
	expect(
		await page.evaluate(() => (window as { __hubCommands?: string[] }).__hubCommands),
	).toContain("open_visualization_viewer");
});

test("copy source puts the Mermaid text on the clipboard", async ({ page, context }) => {
	await context.grantPermissions(["clipboard-read", "clipboard-write"]);
	await showMessage(page, loopbackFlowchart);
	await expand(page, "Expand diagram");
	await viewer(page).getByRole("button", { name: "Copy source" }).click();
	await expect(viewer(page).getByRole("button", { name: "Source copied" })).toBeVisible();
	expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(`${loopbackSource}\n`);
});

test("download SVG and download PNG save a file", async ({ page }) => {
	await showMessage(page, loopbackFlowchart);
	await expand(page, "Expand diagram");
	await expect(stage(page)).toHaveAttribute("data-ready", "true");
	// Zoomed in, the file is still the whole drawing.
	await page.keyboard.press("1");

	const svgDownload = page.waitForEvent("download");
	await viewer(page).getByRole("button", { name: "Download SVG" }).click();
	const svgFile = await svgDownload;
	expect(svgFile.suggestedFilename()).toBe("mermaid.svg");
	const stream = await svgFile.createReadStream();
	const chunks: Buffer[] = [];
	for await (const chunk of stream) {
		chunks.push(Buffer.from(chunk));
	}
	const svg = Buffer.concat(chunks).toString("utf8");
	expect(svg).toContain('xmlns="http://www.w3.org/2000/svg"');
	expect(svg).toContain("hub-server");
	expect(svg).not.toContain("<script");

	const pngDownload = page.waitForEvent("download");
	await viewer(page).getByRole("button", { name: "Download PNG" }).click();
	const pngFile = await pngDownload;
	expect(pngFile.suggestedFilename()).toBe("mermaid.png");
	const png: Buffer[] = [];
	for await (const chunk of await pngFile.createReadStream()) {
		png.push(Buffer.from(chunk));
	}
	// The PNG signature.
	expect(Buffer.concat(png).subarray(0, 8).toString("hex")).toBe("89504e470d0a1a0a");
});

test("a Vega-Lite chart opens in the viewer too, and zooms", async ({ page }) => {
	await showMessage(page, barChart);
	await expand(page, "Expand chart");
	await expect(viewer(page)).toBeVisible();
	await expect(stage(page)).toHaveAttribute("data-ready", "true");
	await expect(shownSvg(page).locator(".mark-rect path")).toHaveCount(2);
	const fitted = await viewBoxOf(shownSvg(page));
	await page.keyboard.press("+");
	await expect.poll(async () => (await viewBoxOf(shownSvg(page))).width).toBeLessThan(fitted.width);
	await page.keyboard.press("Escape");
	await expect(page.getByRole("button", { name: "Expand chart" })).toBeFocused();
});

test("changing the theme while the viewer is open redraws it", async ({ page }) => {
	await page.addInitScript(() => localStorage.setItem("ai-hub:theme", "light"));
	await showMessage(page, loopbackFlowchart);
	await expand(page, "Expand diagram");
	await expect(stage(page)).toHaveAttribute("data-ready", "true");
	await page.keyboard.press("+");
	const zoomed = await viewBoxOf(shownSvg(page));
	const light = await shownSvg(page).evaluate((svg) => svg.outerHTML.length + svg.innerHTML);
	await page.evaluate(() => {
		document.documentElement.dataset.theme = "dark";
	});
	await expect
		.poll(async () => shownSvg(page).evaluate((svg) => svg.outerHTML.length + svg.innerHTML))
		.not.toBe(light);
	await expect(shownSvg(page)).toContainText("Your Mac");
	// The same view: the redraw keeps the zoom.
	await expect
		.poll(async () => (await viewBoxOf(shownSvg(page))).width)
		.toBeCloseTo(zoomed.width, 1);
});

test("on a phone the viewer takes the whole screen and its controls are big enough to tap", async ({
	page,
}) => {
	await page.setViewportSize({ width: 390, height: 844 });
	await showMessage(page, loopbackFlowchart);
	// No hover on touch: the button is there.
	await page.getByRole("button", { name: "Expand diagram" }).click();
	const dialog = viewer(page);
	await expect(dialog).toBeVisible();
	const box = await dialog.boundingBox();
	expect(box).toMatchObject({ x: 0, y: 0, width: 390, height: 844 });
	for (const name of ["Zoom in", "Zoom out", "Fit to screen", "Close", "Download PNG"]) {
		const size = await dialog.getByRole("button", { name }).boundingBox();
		expect(size?.width).toBeGreaterThanOrEqual(44);
		expect(size?.height).toBeGreaterThanOrEqual(44);
	}
	// Fitted to the narrow screen, and nothing sticks out sideways.
	await expect(stage(page)).toHaveAttribute("data-ready", "true");
	expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
});
