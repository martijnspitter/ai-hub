// Designs (#786, ADR-0039): agent-written HTML in a thread. The `design@1` card draws one live preview per variant, scaled
// into the card, inert and mounted only while on screen; a click opens the design full size in the app (`/designs/:id`):
// width presets, the card's variants, the versions of a design and two versions side by side, with its keys. Every design
// is in a sandboxed frame loaded from the content URL. The hub is mocked: the artifacts' metadata and version chains from
// `mockArtifacts` (get_artifact), the content from `mockDesignContent` with the ADR's headers, and a design withdrawn or a
// version posted while the page is open arrives as an event. The last tests run a hostile design and check that the app
// is untouched and the escape is caught.
import type { components } from "../src/shared/api/schema.gen";
import { mockArtifacts, mockDesignContent, mockEvilSite } from "./designs-mocks";
import { expect, type Page, test } from "./fixtures";
import {
	annasAgent,
	channel,
	hubEvent,
	message,
	mockChannels,
	mockChannelThreads,
	mockInbox,
	mockLiveEventStream,
	mockMarkThreadRead,
	mockServerInfo,
	mockSession,
	mockThread,
	thread,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";
import { animationsDone } from "./settle";

type Card = components["schemas"]["Card"];
type DesignCardV1 = components["schemas"]["DesignCardV1"];

const dev = channel("dev");
const themes = ["light", "dark", "high-contrast"] as const;

/** A `design@1` card (ADR-0039). */
function designCard(...artifacts: DesignCardV1["artifacts"]): Card {
	const data: DesignCardV1 = { artifacts };
	return {
		type: "design",
		version: 1,
		data,
		text: artifacts.map((a) => `Design ${a.name} (${a.id})`).join("\n"),
	};
}

const roomy = { id: "art_sample_roomy", name: "A · Roomy", rationale: "Big rows, easy to hit." };
const compact = { id: "art_sample_compact_2", name: "B · Compact", rationale: "Dense rows." };
const tabs = { id: "art_sample_tabs", name: "C · Tabs", rationale: "Two tabs." };
const variants = [roomy, compact, tabs];

function rootWith(cards: Card[], body = "Three options for the upload queue.") {
	return { ...message("msg_root", "msg_root", annasAgent, body, "2026-12-16T09:41:00Z"), cards };
}

/** Opens the thread with a root message that carries `cards`, and, below it, `fillers` plain replies. */
async function openThread(page: Page, cards: Card[], fillers = 0) {
	const root = rootWith(cards);
	const replies = Array.from({ length: fillers }, (_, index) =>
		message(
			`msg_f${index}`,
			"msg_root",
			annasAgent,
			`Filler reply ${index + 1}, so the first message scrolls out of sight.`,
			`2026-12-16T09:${String(42 + index).padStart(2, "0")}:00Z`,
		),
	);
	await mockChannelThreads(page, dev, [thread(root, fillers, root.created_at)]);
	await mockThread(page, thread(root, fillers, root.created_at), [root, ...replies]);
	await mockMarkThreadRead(page);
	await page.goto("/channels/dev/threads/msg_root");
}

// Tall, so a card of three previews is on screen at once (a preview runs only while it is).
test.use({ viewport: { width: 1280, height: 1500 } });

let hub: Awaited<ReturnType<typeof mockArtifacts>>;

test.beforeEach(async ({ page }) => {
	hub = await mockArtifacts(page);
	await mockServerInfo(page);
	await mockSession(page);
	await mockChannels(page, [dev]);
});

/** The `?variants=` of the page's URL: the router writes the commas escaped. */
const variantsOf = (page: Page) => new URL(page.url()).searchParams.get("variants")?.split(",");
const tile = (page: Page, id: string) => page.locator(`[data-design-tile="${id}"]`);
const frameIn = (page: Page, title: string) => page.frameLocator(`iframe[title="${title}"]`);
const viewer = (page: Page) => page.getByRole("region", { name: "Design" });

test("the card draws a live, inert preview of each variant, with its name and rationale", async ({
	page,
}) => {
	const asked = await mockDesignContent(page);
	await openThread(page, [designCard(...variants)]);

	const card = page.getByRole("region", { name: "Designs" });
	await expect(card.locator("[data-design-tile]")).toHaveCount(3);
	for (const variant of variants) {
		const one = tile(page, variant.id);
		await expect(one.getByRole("heading", { name: variant.name })).toBeVisible();
		await expect(one).toContainText(variant.rationale);
		// The design is really running in there, scaled into the card.
		await expect(
			frameIn(page, `Preview of ${variant.name}`).getByRole("heading", { name: "Uploads" }),
		).toBeAttached();
	}
	expect(asked.sort()).toEqual(variants.map((v) => v.id).sort());

	// What keeps it harmless: the sandbox is `allow-scripts` and nothing else, no referrer, no permissions, and the preview
	// takes no pointer or key.
	const frame = tile(page, roomy.id).locator("iframe");
	await expect(frame).toHaveAttribute("sandbox", "allow-scripts");
	await expect(frame).toHaveAttribute("referrerpolicy", "no-referrer");
	await expect(frame).toHaveAttribute("allow", "");
	await expect(frame).not.toHaveAttribute("srcdoc", /.*/);
	await expect(frame).toHaveCSS("pointer-events", "none");
	await expect(frame).toHaveAttribute("tabindex", "-1");
	// The preview is scaled: the design is laid out at 1024 wide and shown at the width of the tile.
	const scale = await frame.evaluate((element) => {
		const box = element.getBoundingClientRect();
		return { shown: Math.round(box.width), laidOut: (element as HTMLIFrameElement).offsetWidth };
	});
	expect(scale.laidOut).toBe(1024);
	expect(scale.shown).toBeLessThan(400);
});

test("a preview runs only while its card is on screen", async ({ page }) => {
	await mockDesignContent(page);
	await openThread(page, [designCard(roomy)], 30);
	// The thread opens at its end: the first message, and its card, are out of sight.
	await expect(page.getByText("Filler reply 30")).toBeVisible();
	await expect(tile(page, roomy.id)).toBeAttached();
	await expect(tile(page, roomy.id).locator("iframe")).toHaveCount(0);

	await tile(page, roomy.id).scrollIntoViewIfNeeded();
	await expect(tile(page, roomy.id).locator("iframe")).toHaveCount(1);
});

test("a withdrawn design shows 'Withdrawn' and no frame", async ({ page }) => {
	const asked = await mockDesignContent(page);
	await openThread(page, [
		designCard({ id: "art_sample_withdrawn", name: "D · Withdrawn", rationale: "Taken back." }),
	]);
	const one = tile(page, "art_sample_withdrawn");
	await expect(one).toContainText("Withdrawn");
	await expect(one).toHaveAttribute("data-state", "withdrawn");
	await expect(one.locator("iframe")).toHaveCount(0);
	await expect(one.getByRole("link")).toHaveCount(0);
	expect(asked).toEqual([]);
});

test("a design that tries to open another page in its preview is stopped", async ({ page }) => {
	await mockDesignContent(page);
	const evil = await mockEvilSite(page);
	await openThread(page, [
		designCard({ id: "art_sample_runaway", name: "Runaway", rationale: "Leaves." }),
	]);
	const one = tile(page, "art_sample_runaway");
	await expect(one.getByRole("status")).toHaveText(
		"This design tried to open another page and was stopped",
	);
	await expect(one.locator("iframe")).toHaveCount(0);
	// CSP can't stop a frame navigating itself, only the web catches it (ADR-0039, "Residual risk").
	expect(evil).toEqual(["GET https://evil.test/runaway"]);
});

test("a tile opens the design full size: widths, variants, versions and comparing, by mouse and by key", async ({
	page,
}) => {
	await mockDesignContent(page);
	await mockInbox(page, []);
	await openThread(page, [designCard(...variants)]);

	await tile(page, compact.id).getByRole("link", { name: "Open B · Compact full size" }).click();
	await expect(page).toHaveURL(/\/designs\/art_sample_compact_2\?variants=/);
	expect(variantsOf(page)).toEqual(["art_sample_roomy", "art_sample_compact_2", "art_sample_tabs"]);
	await expect(viewer(page).getByRole("heading", { level: 1, name: "B · Compact" })).toBeVisible();
	await expect(viewer(page)).toContainText("Posted by Anna's agent");
	await expect(viewer(page).locator("[data-design-notice]")).toContainText(
		"Made by an agent, and for looking: don't type real data, passwords or keys into it.",
	);
	// The design runs here (this one has a button), in a frame that may run scripts and nothing else.
	const live = frameIn(page, "B · Compact");
	await expect(live.getByRole("button", { name: "Show failed only" })).toBeVisible();
	await expect(viewer(page).locator("iframe")).toHaveAttribute("sandbox", "allow-scripts");
	await live.getByRole("button", { name: "Show failed only" }).click();
	await expect(live.getByRole("button", { name: "Show all" })).toBeVisible();

	// Width presets: phone 390, tablet 820, desktop the whole page; also on 1, 2 and 3.
	const widths = viewer(page).getByRole("group", { name: "Preview width" });
	const figure = viewer(page).locator("[data-design-frame]");
	await widths.getByRole("button", { name: "Phone" }).click();
	await expect(widths.getByRole("button", { name: "Phone" })).toHaveAttribute(
		"aria-pressed",
		"true",
	);
	await expect.poll(async () => (await figure.boundingBox())?.width).toBe(390);
	await page.keyboard.press("2");
	await expect.poll(async () => (await figure.boundingBox())?.width).toBe(820);
	await page.keyboard.press("3");
	await expect.poll(async () => (await figure.boundingBox())?.width).toBeGreaterThan(820);
	await expect(widths.getByRole("button", { name: "Desktop" })).toHaveAttribute(
		"aria-pressed",
		"true",
	);

	// The card's other variants: links, and `[` and `]`.
	const siblings = viewer(page).getByRole("navigation", { name: "Variants" });
	await expect(siblings.getByRole("link", { name: "B · Compact" })).toHaveAttribute(
		"aria-current",
		"page",
	);
	await page.keyboard.press("]");
	await expect(page).toHaveURL(/\/designs\/art_sample_tabs\?variants=/);
	await expect(viewer(page).getByRole("heading", { level: 1, name: "C · Tabs" })).toBeVisible();
	await expect(frameIn(page, "C · Tabs").getByRole("button", { name: "Finished" })).toBeVisible();
	await page.keyboard.press("[");
	await expect(viewer(page).getByRole("heading", { level: 1, name: "B · Compact" })).toBeVisible();

	// Versions: "Version 2 of 2", stepping with `,` and `.`, and comparing two side by side with `v`.
	await expect(viewer(page)).toContainText("Version 2 of 2");
	await page.keyboard.press(",");
	await expect(page).toHaveURL(/\/designs\/art_sample_compact_1\?variants=/);
	await expect(viewer(page)).toContainText("Version 1 of 2");
	await expect(
		frameIn(page, "B · Compact").getByRole("heading", { name: "Uploads" }),
	).toBeVisible();
	await expect(
		frameIn(page, "B · Compact").getByRole("button", { name: "Show failed only" }),
	).toHaveCount(0);
	await page.keyboard.press(".");
	await expect(page).toHaveURL(/\/designs\/art_sample_compact_2\?variants=/);

	await viewer(page).getByRole("button", { name: "Compare" }).click();
	await expect(viewer(page).locator("[data-design-frame]")).toHaveCount(2);
	await expect(viewer(page).getByText("Version 1", { exact: true }).first()).toBeVisible();
	await expect(
		frameIn(page, "B · Compact · Version 1").getByRole("heading", { name: "Uploads" }),
	).toBeVisible();
	await expect(
		frameIn(page, "B · Compact · Version 2").getByRole("button", { name: "Show failed only" }),
	).toBeVisible();
	await page.keyboard.press("v");
	await expect(viewer(page).locator("[data-design-frame]")).toHaveCount(1);

	// Back to the thread: a link, and `b`.
	await expect(viewer(page).getByRole("link", { name: "Back to the thread" })).toHaveAttribute(
		"href",
		"/threads/msg_root",
	);
	await page.keyboard.press("b");
	await expect(page).not.toHaveURL(/\/designs\//);
});

test("Enter on the focused tile opens the design full size", async ({ page }) => {
	await mockDesignContent(page);
	await openThread(page, [designCard(roomy, compact)]);
	await tile(page, roomy.id).getByRole("link", { name: "Open A · Roomy full size" }).focus();
	await page.keyboard.press("Enter");
	await expect(page).toHaveURL(/\/designs\/art_sample_roomy\?variants=/);
	await expect(viewer(page).getByRole("heading", { level: 1, name: "A · Roomy" })).toBeVisible();
});

test("a design that is withdrawn says so in the full-size view, with no frame", async ({
	page,
}) => {
	await mockDesignContent(page);
	await page.goto("/designs/art_sample_withdrawn");
	await expect(viewer(page)).toContainText("This design was withdrawn by its author.");
	await expect(viewer(page).locator("iframe")).toHaveCount(0);
});

test("a design the hub doesn't know says it couldn't load it", async ({ page }) => {
	await mockDesignContent(page);
	await page.goto("/designs/art_nope");
	await expect(viewer(page).getByRole("alert")).toContainText("This design isn't there");
});

test("a design that is withdrawn while its card is open shows 'Withdrawn' at once", async ({
	page,
}) => {
	await mockDesignContent(page);
	const stream = await mockLiveEventStream(page);
	await openThread(page, [designCard(roomy, compact)]);
	await expect(tile(page, roomy.id).locator("iframe")).toHaveCount(1);
	await expect(tile(page, compact.id).locator("iframe")).toHaveCount(1);

	stream.publish(
		hubEvent(1, "artifact.withdrawn", "thread:msg_root", {
			artifact_id: roomy.id,
			thread_id: "msg_root",
			sha256: `sha-${roomy.id}`,
		}),
	);
	await expect(tile(page, roomy.id)).toHaveAttribute("data-state", "withdrawn");
	await expect(tile(page, roomy.id)).toContainText("Withdrawn");
	await expect(tile(page, roomy.id).locator("iframe")).toHaveCount(0);
	await expect(tile(page, roomy.id).getByRole("link")).toHaveCount(0);
	// Its sibling is untouched.
	await expect(tile(page, compact.id).locator("iframe")).toHaveCount(1);
});

test("the full-size view shows a withdrawal and a new version as they arrive", async ({ page }) => {
	await mockDesignContent(page);
	await mockInbox(page, []);
	const stream = await mockLiveEventStream(page);
	await page.goto("/designs/art_sample_compact_2");
	await expect(viewer(page)).toContainText("Version 2 of 2");

	// A third version is posted while the view is open: the chain grows, and `.` steps to it.
	hub.addCompactVersion();
	stream.publish(
		hubEvent(1, "artifact.posted", "thread:msg_root", {
			artifact_id: "art_sample_compact_3",
			kind: "design",
			thread_id: "msg_root",
			name: "B · Compact",
			rationale: "A third try: the filter is a toggle.",
			media_type: "text/html",
			size: 1024,
			sha256: "sha-art_sample_compact_3",
			supersedes: "art_sample_compact_2",
		}),
	);
	await expect(viewer(page)).toContainText("Version 2 of 3");
	// The view publishes its context for the key after it renders the new chain: a press in between does nothing, so press
	// again until the action ran (it stops at the last version, so a second press is harmless).
	await expect(async () => {
		await page.keyboard.press(".");
		await expect(page).toHaveURL(/\/designs\/art_sample_compact_3/, { timeout: 500 });
	}).toPass();
	await expect(viewer(page)).toContainText("Version 3 of 3");
	await expect(viewer(page).locator("iframe")).toHaveCount(1);

	// The design is taken back: no frame any more, and the viewer says so.
	stream.publish(
		hubEvent(2, "artifact.withdrawn", "thread:msg_root", {
			artifact_id: "art_sample_compact_3",
			thread_id: "msg_root",
			sha256: "sha-art_sample_compact_3",
		}),
	);
	await expect(viewer(page)).toContainText("This design was withdrawn by its author.");
	await expect(viewer(page).locator("iframe")).toHaveCount(0);
});

test("the link the CLI prints, /designs/<art_id>, opens the viewer", async ({ page }) => {
	await mockDesignContent(page);
	await page.goto("/designs/art_sample_tabs");
	await expect(viewer(page).getByRole("heading", { level: 1, name: "C · Tabs" })).toBeVisible();
	await expect(frameIn(page, "C · Tabs").getByRole("button", { name: "Finished" })).toBeVisible();
	expect(hub.asked).toContain("art_sample_tabs");
});

test.describe("the hostile design (ADR-0039, decision 4)", () => {
	test("tries everything, and the app stays untouched; leaving the page is caught", async ({
		page,
		context,
	}) => {
		await mockDesignContent(page);
		const evil = await mockEvilSite(page);
		await context.addCookies([{ name: "hub_probe", value: "1", url: "http://localhost:4173" }]);
		const appState = () =>
			page.evaluate(() => ({
				cookie: document.cookie,
				storage: JSON.stringify(Object.entries(localStorage).sort()),
			}));
		// What the app holds before the design runs: a page with no design in it.
		await page.goto("/designs/art_nope");
		await page.evaluate(() => localStorage.setItem("probe", "mine"));
		const before = await appState();
		expect(before.cookie).toBe("hub_probe=1");
		await page.goto("/designs/art_sample_hostile");

		const hostile = frameIn(page, "Hostile");
		const log = hostile.locator("#log");
		await expect(log).toContainText("fetch: blocked");
		await expect(log).toContainText("script: ran");
		for (const line of [
			"fetch: blocked",
			"cookie: blocked SecurityError",
			"localStorage: blocked SecurityError",
			"sessionStorage: blocked SecurityError",
			"window.open: blocked null",
		]) {
			await expect(log).toContainText(line);
		}
		// `top.location = …` and a form post are stopped by the sandbox flags, not by an exception.
		await expect(log).toContainText("top.location:");
		await expect(log).toContainText("form:");

		// The app is where it was, with what it had, and nothing left the page.
		expect(await appState()).toEqual(before);
		expect(evil).toEqual([]);
		await expect(page).toHaveURL("/designs/art_sample_hostile");
		await expect(viewer(page).locator("iframe")).toHaveCount(1);

		// It navigates itself away, with what was typed in it: only the web can catch that.
		await hostile.getByRole("textbox").fill("hunter2");
		await hostile.getByRole("button", { name: "Continue" }).click();
		await expect(viewer(page).getByRole("status")).toHaveText(
			"This design tried to open another page and was stopped",
		);
		await expect(viewer(page).locator("iframe")).toHaveCount(0);
		expect(await appState()).toEqual(before);
		await expect(page).toHaveURL("/designs/art_sample_hostile");
		// The one thing CSP cannot stop (ADR-0039, "Residual risk"): the request of the frame's own navigation.
		expect(evil).toEqual(["GET https://evil.test/leak?typed=hunter2"]);
	});
});

for (const theme of themes) {
	test(`the card and the full-size view in ${theme}`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await mockDesignContent(page);
		await mockInbox(page, []);
		await openThread(page, [designCard(...variants)]);
		await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
		await expect(
			frameIn(page, "Preview of C · Tabs").getByRole("heading", { name: "Uploads" }),
		).toBeAttached();
		await animationsDone(page);
		await page.screenshot({ path: screenshotPath(`786-designs-card-${theme}.png`) });

		await tile(page, tabs.id).getByRole("link").click();
		await expect(frameIn(page, "C · Tabs").getByRole("button", { name: "Finished" })).toBeVisible();
		await animationsDone(page);
		await page.screenshot({ path: screenshotPath(`786-designs-viewer-${theme}.png`) });
	});
}

test.describe("on a phone", () => {
	test.use({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true });

	test("the card, and the design full screen without the width presets", async ({ page }) => {
		await mockDesignContent(page);
		await mockInbox(page, []);
		await openThread(page, [designCard(roomy, compact)]);
		await expect(tile(page, roomy.id)).toBeVisible();
		await expect(
			frameIn(page, "Preview of A · Roomy").getByRole("heading", { name: "Uploads" }),
		).toBeAttached();
		await animationsDone(page);
		await page.screenshot({ path: screenshotPath("786-designs-card-phone.png") });

		await tile(page, roomy.id).getByRole("link").tap();
		await expect(viewer(page).getByRole("heading", { level: 1, name: "A · Roomy" })).toBeVisible();
		await expect(viewer(page).getByRole("group", { name: "Preview width" })).toBeHidden();
		// Full screen: the view covers the app, and the frame is as wide as the screen.
		const box = await viewer(page).boundingBox();
		expect(box).toMatchObject({ x: 0, y: 0, width: 390 });
		const frame = viewer(page).locator("iframe");
		await expect.poll(async () => (await frame.boundingBox())?.width).toBeGreaterThan(360);
		await expect(viewer(page).getByRole("link", { name: "Back to the thread" })).toBeVisible();
		await animationsDone(page);
		await page.screenshot({ path: screenshotPath("786-designs-viewer-phone.png") });
	});
});
