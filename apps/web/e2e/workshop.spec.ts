/// <reference lib="dom" />

// The component workshop (#214): every shared component in every state, in light, dark and high contrast. Each theme
// is checked for what is on the page and screenshotted: against the committed baseline of this platform
// (`-darwin` from a Mac, `-linux` from the Playwright image CI and `make e2e-baselines-linux` run in, #845), and into
// docs/screenshots/214-workshop-*.png with DOC_SCREENSHOTS=1 (UPDATE_WORKSHOP_BASELINES=1 records this machine's baselines).
import { existsSync, mkdirSync, writeFileSync } from "node:fs";
import { dirname } from "node:path";
import { expect, type Locator, type Page, type TestInfo, test } from "./fixtures";
import { mockEventStream, mockServerInfo, mockSession } from "./hub-mocks";
import { docScreenshotPath, screenshotPath } from "./screenshots";
import { animationsDone } from "./settle";

// The Markdown editor's specimens show the rich field (its chunk is refused in the other specs, see fixtures.ts).
test.use({ richEditor: true });

const themes = ["light", "dark", "high-contrast"] as const;

const sections = [
	"Button",
	"Icon button",
	"Text fields",
	"Choices",
	"Overlays",
	"Toast",
	"Tabs",
	"Marks",
	"List",
	"Navigation section",
	"Overview panel",
	"Working indicator",
	"Answer line",
];

const groupRoots = {
	components: "#workshop",
	"reference-tags": "#workshop-reference-tags",
	"scroll-area": "#workshop-scroll-area",
	"command-results": "#workshop-command-results",
	"new-thread": "#workshop-new-thread",
	scheduled: "#workshop-scheduled",
	"split-button": "#workshop-split-button",
	addressed: "#workshop-addressed",
	designs: "#workshop-designs",
	diffs: "#workshop-diffs",
	onboarding: "#workshop-onboarding",
	"settings-page": "#workshop-settings-page",
	machines: "#workshop-machines",
	"markdown-editor": "#workshop-markdown-editor",
	org: "#workshop-org",
	drilldown: "#workshop-drilldown",
} as const;
type Group = keyof typeof groupRoots;

/**
 * Opens one group of the workshop alone (`/workshop?only=<group>`), and with `part` one of its `data-specimen-part`s
 * (#831): a shot is of an element that sits at the same place whatever the other specimens look like, so a specimen that
 * grows fails its own shots and no others, and the page draws one group instead of everything. The groups are named in
 * `WorkshopView`.
 */
async function open(page: Page, theme: (typeof themes)[number], group: Group, part?: string) {
	await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
	// Only the Markdown editor's own specimens show the rich field: the forms (new thread, Send later) hold the textarea it
	// draws first, whenever the chunk would have arrived.
	if (group !== "markdown-editor") {
		await page.route("**/assets/markdown-editor-rich-*.js", (route) => route.abort());
	}
	// Tall, so the whole page is on screen: the app scrolls its main area, not the document.
	await page.setViewportSize({ width: 1440, height: 4000 });
	await mockSession(page);
	await mockServerInfo(page);
	await mockEventStream(page);
	const query = new URLSearchParams({ only: group, ...(part ? { part } : {}) });
	await page.goto(`/workshop?${query}`);
	await expect(page.locator(groupRoots[group])).toBeVisible();
	await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
	await page.evaluate(() => document.fonts.ready);
}

/** Compares with the committed baseline (required under CI, optional on a platform without one); always attaches the image. */
async function shoot(target: Locator, name: string, info: TestInfo, docName?: string) {
	const body = await target.screenshot({ animations: "disabled" });
	await info.attach(name, { body, contentType: "image/png" });
	if (process.env.DOC_SCREENSHOTS && docName) {
		await target.screenshot({ path: docScreenshotPath(docName), animations: "disabled" });
	}
	if (process.env.CI) {
		// CI's `screenshots` artifact carries every shot under workshop-baselines/, named as its snapshot.
		const out = screenshotPath(`workshop-baselines/${name}`);
		mkdirSync(dirname(out), { recursive: true });
		writeFileSync(out, body);
	}
	if (process.env.UPDATE_WORKSHOP_BASELINES) {
		// `UPDATE_WORKSHOP_BASELINES=1 make e2e` records this machine's (Darwin) baselines. The Linux ones are made by
		// `make e2e-baselines-linux` (the Playwright image CI runs in, only the shots that are new or changed): don't
		// copy them from here.
		mkdirSync(dirname(info.snapshotPath(name)), { recursive: true });
		writeFileSync(info.snapshotPath(name), body);
	}
	// Under CI a missing baseline fails (#477): the comparison is the point, and skipping it would pass unchecked.
	// Soft, so one run still goes on and records every missing baseline above (a test with several shots needs one
	// CI run to name them all, not one per shot); the test fails at its end all the same.
	if (process.env.CI || existsSync(info.snapshotPath(name))) {
		await expect.soft(target).toHaveScreenshot(name, {
			animations: "disabled",
			maxDiffPixelRatio: 0.01,
		});
	}
}

for (const theme of themes) {
	test.describe(`workshop in ${theme}`, () => {
		test("shows every component and its states", async ({ page }, info) => {
			await open(page, theme, "components");
			const workshop = page.locator("#workshop");
			for (const title of sections) {
				await expect(
					workshop.getByRole("heading", { level: 2, name: title, exact: true }),
				).toBeVisible();
			}
			// States, not just components: disabled, invalid, checked, selected.
			await expect(workshop.getByRole("button", { name: "Primary", disabled: true })).toBeVisible();
			await expect(workshop.getByRole("textbox", { name: "Input" }).nth(3)).toHaveAttribute(
				"aria-invalid",
				"true",
			);
			// An icon button's states: pressed and expanded are announced, and its tooltip says the name and the key.
			await expect(workshop.getByRole("button", { name: "Muted" })).toHaveAttribute(
				"aria-pressed",
				"true",
			);
			await expect(workshop.getByRole("button", { name: "Show the Overview" })).toHaveAttribute(
				"aria-expanded",
				"true",
			);
			await workshop.getByRole("button", { name: "Hide the Overview" }).focus();
			await expect(page.getByText("Hide the Overview · ]")).toBeVisible();
			await page.evaluate(() => (document.activeElement as HTMLElement).blur());
			await expect(workshop.getByRole("checkbox", { name: "Checked", exact: true })).toBeChecked();
			await expect(workshop.getByRole("checkbox", { name: "Indeterminate" })).toHaveAttribute(
				"aria-checked",
				"mixed",
			);
			await expect(workshop.getByRole("switch", { name: "On", exact: true })).toBeChecked();
			await expect(
				workshop.getByRole("listitem").filter({ hasText: "Flaky upload retries" }),
			).toHaveAttribute("aria-current", "true");
			// An agent is a hexagon and a person is round, in every theme.
			await expect(workshop.locator('[data-avatar="hexagon"]').first()).toBeVisible();
			await expect(workshop.locator('[data-avatar="round"]').first()).toBeVisible();
			// A tag beside a long title in a narrow box keeps one line (#689).
			const tag = workshop.locator('[data-sample="badge-narrow"]').getByText("In progress");
			const height = await tag.evaluate((el) => {
				const style = getComputedStyle(el);
				const line =
					Number.parseFloat(style.lineHeight) +
					Number.parseFloat(style.paddingTop) +
					Number.parseFloat(style.paddingBottom);
				return { actual: el.getBoundingClientRect().height, line };
			});
			expect(height.actual).toBeLessThanOrEqual(height.line + 1);
			// No raw colour: the page is drawn from the theme's tokens.
			const colours = await page.evaluate(() => {
				const style = getComputedStyle(document.body);
				return { background: style.backgroundColor, text: style.color };
			});
			expect(colours.background).not.toBe(colours.text);

			await shoot(workshop, `workshop-${theme}.png`, info, `214-workshop-${theme}.png`);
		});

		// The reference tag (#729): one tag per item, its state and CI inside it, in words for hover and screen readers,
		// on one line in a message and in the Overview's narrow column. A pull request is split, an issue a rail.
		test("reference tag: one tag each, a pull request split, an issue a rail", async ({
			page,
		}, info) => {
			await open(page, theme, "reference-tags", "states");
			const specimens = page.locator('#workshop-reference-tags [data-specimen-part="states"]');
			const tagsOf = (name: string) =>
				specimens
					.locator("[data-reference-tag]")
					.filter({ has: page.getByRole("link", { name, exact: true }) });
			// A merged pull request whose CI failed: one split tag, the mark and short label (#754), the state and CI in it.
			const merged = tagsOf("acme/web-app#819, pull request on GitHub");
			await expect(merged).toHaveCount(2); // in the message and in the Overview
			for (const tag of await merged.all()) {
				await expect(tag).toHaveAttribute("data-reference-tag", "split");
				await expect(tag.locator('[data-reference-provider="github"]')).toBeVisible();
				await expect(tag.locator("[data-reference-label]")).toHaveAttribute(
					"title",
					"acme/web-app#819, pull request on GitHub",
				);
				await expect(tag.locator("[data-reference-repo]")).toHaveText("web-app");
				await expect(tag.locator("[data-reference-number]")).toHaveText("#819");
				await expect(tag).toContainText("Merged");
				await expect(tag).toContainText("CI failed · 2 of 5");
				await expect(tag.locator('[data-reference-tag-ci="failed"]')).toHaveAttribute(
					"title",
					"CI failed · 2 of 5",
				);
				const box = await tag.boundingBox();
				expect(box?.height).toBeLessThanOrEqual(24); // one line
			}
			// Issues, GitHub and Linear: a rail with the state or status in words (#761), and no CI.
			for (const [name, state] of [
				["acme/web-app#826, issue on GitHub", "Open"],
				["acme/web-app#827, issue on GitHub", "Closed"],
				["acme/web-app#830, issue on GitHub", "In progress"],
				["acme/web-app#833, issue on GitHub", "Duplicate"],
				["ENG-1235, issue on Linear", "In progress"],
				["ENG-1236, issue on Linear", "Done"],
			] as const) {
				const tags = tagsOf(name);
				await expect(tags).toHaveCount(2);
				for (const tag of await tags.all()) {
					await expect(tag).toHaveAttribute("data-reference-tag", "rail");
					await expect(tag).toHaveAttribute("data-reference-tag-state", state);
					await expect(tag.locator("[data-reference-tag-ci]")).toHaveCount(0);
				}
			}
			// An unknown state: the tag without its state part.
			const unknown = tagsOf("acme/web-app#834, pull request on GitHub");
			await expect(unknown).toHaveCount(2);
			for (const tag of await unknown.all()) {
				await expect(tag).not.toHaveAttribute("data-reference-tag-state");
			}
			// A long repo name in the Overview's column: the name is cut, never the number (#754).
			const long = specimens.locator("[data-reference-tag-overview] [data-reference-tag]").filter({
				has: page.getByRole("link", {
					name: "acme/web-app-with-a-long-name#836, pull request on GitHub",
					exact: true,
				}),
			});
			const cut = (el: Element) => el.scrollWidth > el.clientWidth;
			expect(await long.locator("[data-reference-repo]").evaluate(cut)).toBe(true);
			expect(await long.locator("[data-reference-number]").evaluate(cut)).toBe(false);
			// A state alone: no title in any of them (#835 has its own part).
			await expect(specimens.locator("[data-reference-title]")).toHaveCount(0);
			await shoot(specimens, `workshop-reference-tags-states-${theme}.png`, info);
		});

		// The title in the tag (#835): cut at the max width, whole when it fits, none, withheld, a long repo with a long
		// title (the title goes first), in a sentence, in the Overview's column and in a phone's width.
		test("reference tag titles: cut at the max width, whole when short, none and withheld as before", async ({
			page,
		}, info) => {
			await open(page, theme, "reference-tags", "titles");
			const part = page.locator('#workshop-reference-tags [data-specimen-part="titles"]');
			const message = part.locator('[data-reference-tag-group="title-long"]');
			const group = (key: string) => part.locator(`[data-reference-tag-group="title-${key}"]`);
			const titleOf = (tag: Locator) =>
				tag.locator("[data-reference-title]").evaluate((el) => ({
					shown: el.clientWidth,
					whole: el.scrollWidth,
					max: Number.parseFloat(getComputedStyle(el).maxWidth),
				}));
			// A long title is cut at the max width with an ellipsis, on one line, with the number and state whole.
			for (const tag of await message.locator("[data-reference-tag]").all()) {
				const title = await titleOf(tag);
				expect(title.shown).toBeLessThan(title.whole);
				expect(title.shown).toBeLessThanOrEqual(Math.ceil(title.max));
				expect((await tag.boundingBox())?.height).toBeLessThanOrEqual(24);
				const number = tag.locator("[data-reference-number]");
				expect(await number.evaluate((el) => el.scrollWidth > el.clientWidth)).toBe(false);
			}
			// A short one is whole.
			for (const tag of await group("short").locator("[data-reference-tag]").all()) {
				const title = await titleOf(tag);
				expect(title.shown).toBe(title.whole);
			}
			// None and withheld: the tag as it was.
			for (const key of ["none", "withheld"]) {
				await expect(group(key).locator("[data-reference-title]")).toHaveCount(0);
			}
			// The full title is the tooltip and the accessible name.
			const first = message.locator("[data-reference-label]").first();
			await expect(first).toHaveAttribute(
				"title",
				/^acme\/web-app#2001 Retry flaky uploads.*, pull request on GitHub$/,
			);
			// A long repo with a long title: the title gives way first, the repo only after.
			const crowded = group("long-repo").locator("[data-reference-tag]");
			expect(
				await crowded
					.locator("[data-reference-number]")
					.evaluate((el) => el.scrollWidth > el.clientWidth),
			).toBe(false);
			// In the Overview's column the container cuts the title further than the max width.
			const narrow = part.locator("[data-reference-tag-overview] [data-reference-tag]").first();
			const inColumn = await titleOf(narrow);
			expect(inColumn.shown).toBeLessThan(inColumn.max);
			await shoot(part, `workshop-reference-tags-titles-${theme}.png`, info);
		});

		// "View diff" at the end of a pull request's tag (#445): in a message, in the Overview and on a phone's width; an
		// issue's tag has none, and the one whose read is on its way shows the running glyph.
		test("reference tag: View diff ends a pull request's tag, an issue's has none", async ({
			page,
		}, info) => {
			await open(page, theme, "reference-tags", "diff");
			const part = page.locator('#workshop-reference-tags [data-specimen-part="diff"]');
			const message = part.locator('[data-reference-tag-group="title-long"]');
			const pulls = message.locator('[data-reference-tag="split"]');
			await expect(pulls).toHaveCount(1);
			await expect(pulls.getByRole("button", { name: "View diff" })).toHaveAttribute(
				"aria-busy",
				"true",
			);
			await expect(
				message.locator('[data-reference-tag="rail"]').getByRole("button", { name: "View diff" }),
			).toHaveCount(0);
			const prose = part.locator("[data-reference-tag-prose]");
			const idle = prose.locator('[data-reference-tag="split"]').getByRole("button", {
				name: "View diff",
			});
			await expect(idle).toHaveCount(2);
			await expect(idle.first()).toHaveAttribute("aria-busy", "false");
			// The action is its own part of the tag, after the state and CI, with a rule before it.
			const tag = prose.locator('[data-reference-tag="split"]').first();
			const box = await tag.boundingBox();
			const action = await tag.getByRole("button", { name: "View diff" }).boundingBox();
			expect(box && action && action.x + action.width <= box.x + box.width + 1).toBe(true);
			expect(box?.height).toBeLessThanOrEqual(24);
			await shoot(part, `workshop-reference-tags-diff-${theme}.png`, info);
		});

		test("reference tag: View diff on a phone's width", async ({ page }, info) => {
			await open(page, theme, "reference-tags", "diff-phone");
			const part = page.locator('#workshop-reference-tags [data-specimen-part="diff-phone"]');
			expect((await part.boundingBox())?.width).toBeLessThanOrEqual(352);
			for (const tag of await part.locator('[data-reference-tag="split"]').all()) {
				const box = await tag.boundingBox();
				const frame = await part.boundingBox();
				expect(box && frame && box.x + box.width <= frame.x + frame.width).toBe(true);
			}
			await shoot(part, `workshop-reference-tags-diff-phone-${theme}.png`, info);
		});

		// A commit's tag (#850): no state and no CI, its short sha and its first line, and the same View diff.
		test("reference tag: a commit is a split tag with its title and View diff, and no state or CI", async ({
			page,
		}, info) => {
			await open(page, theme, "reference-tags", "commit");
			const part = page.locator('#workshop-reference-tags [data-specimen-part="commit"]');
			const tags = part.locator('[data-reference-tag="split"]');
			await expect(tags.first()).toBeVisible();
			await expect(part.locator("[data-reference-state], [data-reference-tag-ci]")).toHaveCount(
				// The one pull request in the sentence has both.
				2,
			);
			const message = part.locator('[data-reference-tag-group="commit-long"]');
			await expect(message.locator("[data-reference-label]")).toContainText("web-app@4e1c9d4");
			await expect(
				message.locator('[data-reference-tag="split"]').getByRole("button", { name: "View diff" }),
			).toHaveAttribute("aria-busy", "false");
			// The first commit is the one whose read is on its way.
			await expect(
				part
					.locator('[data-reference-tag-group="commit-none"]')
					.getByRole("button", { name: "View diff" }),
			).toHaveAttribute("aria-busy", "true");
			const none = part.locator('[data-reference-tag-group="commit-none"] [data-reference-tag]');
			await expect(none.locator("[data-reference-title]")).toHaveCount(0);
			const withheld = part.locator(
				'[data-reference-tag-group="commit-withheld"] [data-reference-tag]',
			);
			await expect(withheld.locator("[data-reference-title]")).toHaveCount(0);
			for (const tag of await tags.all()) {
				expect((await tag.boundingBox())?.height).toBeLessThanOrEqual(24);
			}
			await shoot(part, `workshop-reference-tags-commit-${theme}.png`, info);
		});

		test("reference tag: a commit on a phone's width", async ({ page }, info) => {
			await open(page, theme, "reference-tags", "commit-phone");
			const part = page.locator('#workshop-reference-tags [data-specimen-part="commit-phone"]');
			expect((await part.boundingBox())?.width).toBeLessThanOrEqual(352);
			for (const tag of await part.locator('[data-reference-tag="split"]').all()) {
				const box = await tag.boundingBox();
				const frame = await part.boundingBox();
				expect(box && frame && box.x + box.width <= frame.x + frame.width).toBe(true);
				expect(box?.height).toBeLessThanOrEqual(24); // one line
			}
			await shoot(part, `workshop-reference-tags-commit-phone-${theme}.png`, info);
		});

		test("reference tag titles on a phone's width", async ({ page }, info) => {
			await open(page, theme, "reference-tags", "phone");
			const part = page.locator('#workshop-reference-tags [data-specimen-part="phone"]');
			expect((await part.boundingBox())?.width).toBeLessThanOrEqual(352);
			for (const tag of await part.locator("[data-reference-tag]").all()) {
				const box = await tag.boundingBox();
				const frame = await part.boundingBox();
				expect(box && frame && box.x + box.width <= frame.x + frame.width).toBe(true);
				expect(box?.height).toBeLessThanOrEqual(24); // one line
			}
			await shoot(part, `workshop-reference-tags-phone-${theme}.png`, info);
		});

		// The scroll area (#754): its scroll bar hidden, a fade at each edge with more beyond it, none at an end.
		test("scroll area: a fade where there is more, none at the ends", async ({ page }, info) => {
			await open(page, theme, "scroll-area");
			const specimens = page.locator("#workshop-scroll-area");
			const area = (name: string) => specimens.locator(`[data-specimen-part="${name}"]`);
			const fade = (name: string, edge: "start" | "end") =>
				area(name).locator(`xpath=../*[@data-scroll-fade="${edge}"]`);
			await area("middle").evaluate((element) => {
				element.scrollTop = (element.scrollHeight - element.clientHeight) / 2;
			});
			for (const [name, start, end] of [
				["top", false, true],
				["middle", true, true],
				["end", true, false],
				["sideways", false, true],
				["short", false, false],
			] as const) {
				for (const [edge, shown] of [
					["start", start],
					["end", end],
				] as const) {
					const target = expect(fade(name, edge), `${name} ${edge}`);
					await (shown
						? target.toHaveAttribute("data-shown")
						: target.not.toHaveAttribute("data-shown"));
				}
				// No scroll bar takes width.
				expect(
					await area(name).evaluate((element) => getComputedStyle(element).scrollbarWidth),
				).toBe("none");
			}
			await animationsDone(page);
			await shoot(specimens, `workshop-scroll-area-${theme}.png`, info);
		});

		// The command result card (#752): the frame in each state, /standup in columns and /review in tabs.
		test("command result: the frame names its command, and each layout holds its sections", async ({
			page,
		}) => {
			await open(page, theme, "command-results");
			const specimens = page.locator("#workshop-command-results");
			const frames = specimens.locator('[data-specimen-part="frames"]');
			for (const state of ["queued", "running", "failed", "superseded"]) {
				await expect(frames.locator(`[data-command-result="${state}"]`)).toBeVisible();
			}
			const failed = frames.locator('[data-command-result="failed"]');
			await expect(failed).toContainText("/review");
			await expect(failed.getByRole("button", { name: "Run again" })).toBeVisible();

			const standup = specimens.locator('[data-specimen-part="standup"]');
			const columns = standup.locator('[data-variant="columns"]');
			for (const name of ["Yesterday", "Today", "Needs you"]) {
				await expect(columns.getByRole("region", { name, exact: true })).toBeVisible();
			}
			await expect(
				columns.getByRole("link", {
					name: "acme/web-app#812, pull request on GitHub",
					exact: true,
				}),
			).toBeVisible();

			const review = specimens.locator('[data-specimen-part="review"]');
			const tabs = review.locator('[data-variant="tabs"]');
			await expect(tabs.getByText("Ready after small fixes")).toBeVisible();
			await expect(tabs.getByRole("tab", { name: "Changes 2", selected: true })).toBeVisible();
			// The finding sits on its line in the diff.
			const queue = tabs.getByRole("figure", { name: "Changes in apps/web/src/upload/queue.ts" });
			await expect(queue.getByRole("row", { name: "Finding on line 42" })).toContainText(
				"Two retries can finish together",
			);
			await tabs.getByRole("tab", { name: "Findings 3" }).click();
			await expect(
				tabs.getByRole("tabpanel", { name: "Findings 3" }).locator('[data-finding="high"]'),
			).toBeVisible();
			await expect(
				tabs.getByRole("tabpanel", { name: "Findings 3" }).locator("[data-finding]"),
			).toHaveCount(3);
			// Both diagrams, before and after, are drawn.
			await tabs.getByRole("tab", { name: "Diagrams" }).click();
			await expect(
				tabs
					.getByRole("tabpanel", { name: "Diagrams" })
					.locator('[data-visualization][data-state="drawn"]'),
			).toHaveCount(2);
		});

		// One shot per part, each its own test: the section is taller than the viewport, and a missing baseline in one
		// part must not keep CI from recording the others.
		for (const part of ["frames", "standup", "review"]) {
			test(`command result: the ${part} as they look`, async ({ page }, info) => {
				await open(page, theme, "command-results", part);
				const target = page.locator(`#workshop-command-results [data-specimen-part="${part}"]`);
				await expect(target).toBeVisible();
				await animationsDone(page);
				await shoot(target, `workshop-command-results-${part}-${theme}.png`, info);
			});
		}

		// The channel without a composer and the New thread form (#769): the channel, then the form in its states.
		test("new thread: a channel has no composer, and the form in each of its states", async ({
			page,
		}) => {
			await open(page, theme, "new-thread");
			const specimens = page.locator("#workshop-new-thread");
			const channel = specimens.locator('[data-specimen-part="channel"]');
			// No text field in the channel: the way in is the New thread button.
			await expect(channel.getByRole("textbox")).toHaveCount(0);
			await expect(
				channel.locator('[data-frame="button"]').getByRole("button", { name: "New thread" }),
			).toBeVisible();
			await expect(channel.locator('[data-frame="empty"]')).toContainText("No threads yet");

			const section = specimens.locator('[data-specimen-part="dialog"]');
			const scene = section.locator('[data-frame="scene"]');
			const filled = scene.getByRole("form", { name: "New thread in #dev" });
			await expect(filled.getByRole("textbox", { name: "Title" })).toHaveValue(
				"Retry queue: two retries finish together",
			);
			await expect(filled.getByRole("textbox", { name: /First message/ })).toBeVisible();
			await expect(filled.getByRole("switch")).toBeChecked();
			// The repo is the channel's unless chosen otherwise: here another, and the channel's is said.
			await expect(filled).toContainText("acme/api");
			await expect(filled).toContainText("#dev's repo is acme/web-app.");

			const error = section.locator('[data-frame="error"]');
			await expect(error.getByRole("alert")).toContainText("Give the thread a title");
			await expect(error.getByRole("textbox", { name: "Title" })).toHaveAttribute(
				"aria-invalid",
				"true",
			);

			// A command replaces the message: its arguments as the argument form draws them, and the root it makes.
			const command = section.locator('[data-frame="command"]');
			await expect(
				command.getByRole("tab", { name: "Run a command", selected: true }),
			).toBeVisible();
			await expect(command.getByRole("textbox", { name: /Pull request/ })).toHaveValue(
				"acme/web-app#812",
			);
			await expect(command.getByTestId("new-thread-root")).toContainText(
				"/review acme/web-app#812",
			);
			await expect(command.getByRole("switch")).toHaveCount(0);

			const phone = section.locator('[data-frame="phone"]');
			await expect(phone.getByRole("textbox", { name: "Title" })).toBeVisible();
			await expect(phone.getByRole("button", { name: "Start thread" })).toBeVisible();
		});

		// One shot per part (the section is taller than the viewport), as the command results'.
		for (const part of ["channel", "dialog"]) {
			test(`new thread: ${part} as they look`, async ({ page }, info) => {
				await open(page, theme, "new-thread", part);
				const target = page.locator(`#workshop-new-thread [data-specimen-part="${part}"]`);
				await expect(target).toBeVisible();
				await animationsDone(page);
				await shoot(target, `workshop-new-thread-${part}-${theme}.png`, info);
			});
		}

		// A settings page (#802): small cards pair up on a wide page, a wide card spans the row, and a phone gets one column
		// with the cards' padding. The layout answers the page's width, so the two frames show both at once.
		test("settings page: small cards pair up, a wide card spans, a phone has one column", async ({
			page,
		}, info) => {
			await open(page, theme, "settings-page");
			const section = page.locator("#workshop-settings-page");
			await expect(section.getByRole("heading", { level: 2, name: "Settings page" })).toBeVisible();
			const boxes = async (frame: string) => {
				const cards = section.locator(`[data-frame="${frame}"]`).getByRole("region");
				await expect(cards).toHaveCount(4);
				return Promise.all((await cards.all()).map((card) => card.boundingBox()));
			};
			const [one, two, wide, last] = await boxes("desktop");
			expect(one && two && wide && last).toBeTruthy();
			// Two per row from 60rem of page width: the first two side by side, the wide one under them across both.
			expect(two?.y).toBe(one?.y);
			expect(two?.x).toBeGreaterThan((one?.x ?? 0) + (one?.width ?? 0) - 1);
			expect(wide?.y).toBeGreaterThan((one?.y ?? 0) + (one?.height ?? 0) - 1);
			expect(wide?.width).toBeCloseTo((two?.x ?? 0) + (two?.width ?? 0) - (one?.x ?? 0), 0);
			const [first, second, wideOnPhone] = await boxes("phone");
			expect(second?.y).toBeGreaterThan((first?.y ?? 0) + (first?.height ?? 0) - 1);
			expect(wideOnPhone?.width).toBe(first?.width);
			const phone = section.locator('[data-frame="phone"]').getByRole("region", {
				name: "Browser notifications",
			});
			// The cards keep their padding on a phone: the heading is inset from the card's edge.
			const heading = await phone
				.getByRole("heading", { name: "Browser notifications" })
				.boundingBox();
			expect((heading?.x ?? 0) - (first?.x ?? 0)).toBeGreaterThanOrEqual(16);
			await animationsDone(page);
			await shoot(section, `workshop-settings-page-${theme}.png`, info);
		});

		// The split button (#787): each state, its menu open (a popup), and its menu as a sheet on a phone. The parts
		// disable separately; the chevron has its own name and opens from the keyboard.
		test("split button: its states, its menu, and the menu as a sheet on a phone", async ({
			page,
		}, info) => {
			await open(page, theme, "split-button");
			const specimens = page.locator("#workshop-split-button");
			const states = specimens.locator('[data-specimen-part="states"]');
			const state = (name: string) => states.locator(`[data-state="${name}"]`);
			const chevron = (name: string) => state(name).getByRole("button", { name: /^More publish/ });
			const primary = (name: string) =>
				state(name).getByRole("button", { name: "Publish", exact: true });

			await expect(primary("primary")).toBeEnabled();
			await expect(chevron("primary")).toBeEnabled();
			await expect(primary("chevron-disabled")).toBeEnabled();
			await expect(chevron("chevron-disabled")).toBeDisabled();
			await expect(primary("primary-disabled")).toBeDisabled();
			await expect(chevron("primary-disabled")).toBeEnabled();
			await expect(primary("disabled")).toBeDisabled();
			await expect(chevron("disabled")).toBeDisabled();
			await shoot(states, `workshop-split-button-states-${theme}.png`, info);

			// Tab from the primary part lands on the chevron; ↓ opens the menu with the variants and their keys.
			await primary("primary").focus();
			await page.keyboard.press("Tab");
			await expect(chevron("primary")).toBeFocused();
			await page.keyboard.press("ArrowDown");
			const menu = page.getByRole("menu", { name: "More publish options" });
			await expect(menu.getByRole("menuitem", { name: /Publish later…/ })).toBeVisible();
			await expect(menu.getByRole("menuitem", { name: /Save as draft/ })).toBeVisible();
			await page.mouse.move(0, 0);
			await shoot(menu, `workshop-split-button-menu-${theme}.png`, info);
			await page.keyboard.press("Escape");
			await expect(menu).toBeHidden();

			// On a phone the menu rises as a sheet of 44px items, and the chevron is 44px square.
			await page.setViewportSize({ width: 390, height: 844 });
			const sheetChevron = state("sheet").getByRole("button", { name: "More publish options" });
			expect((await sheetChevron.boundingBox())?.width).toBeGreaterThanOrEqual(44);
			expect((await sheetChevron.boundingBox())?.height).toBeGreaterThanOrEqual(44);
			await sheetChevron.click();
			const sheet = page.getByRole("dialog", { name: "More publish options" });
			const later = sheet.getByRole("button", { name: "Publish later…" });
			await expect(later).toBeVisible();
			expect((await later.boundingBox())?.height).toBeGreaterThanOrEqual(44);
			await page.mouse.move(0, 0);
			await animationsDone(page);
			await shoot(sheet, `workshop-split-button-sheet-${theme}.png`, info);
			await later.click();
			await expect(sheet).toBeHidden();
		});

		// The addressed chip (#833): "For Anna's agent" above a composer's input, one per agent, each removable by a button that
		// names what removing does. On a phone the chips wrap and the buttons are 44px.
		test("addressed chip: one agent, several, and the same on a phone", async ({ page }, info) => {
			await open(page, theme, "addressed");
			const specimens = page.locator("#workshop-addressed");
			const states = specimens.locator('[data-specimen-part="states"]');
			const several = states.locator('[data-state="several"]');
			const chips = (name: string) =>
				states.locator(`[data-state="${name}"]`).getByRole("list", { name: "This message is for" });

			await expect(chips("one").getByText("For Anna's agent")).toBeVisible();
			await expect(chips("several").getByRole("listitem")).toHaveText([
				"For Anna's agent",
				"For Bob's agent",
				"For Carol's agent",
			]);
			await expect(
				chips("one").getByRole("button", {
					name: "Remove: this message is no longer for Anna's agent",
				}),
			).toBeEnabled();
			await animationsDone(page);
			await shoot(states, `workshop-addressed-states-${theme}.png`, info);

			await page.setViewportSize({ width: 390, height: 844 });
			const remove = several.getByRole("button", {
				name: "Remove: this message is no longer for Carol's agent",
			});
			expect((await remove.boundingBox())?.height).toBeGreaterThanOrEqual(44);
			expect((await remove.boundingBox())?.width).toBeGreaterThanOrEqual(44);
			await animationsDone(page);
			await shoot(several, `workshop-addressed-phone-${theme}.png`, info);
		});

		// Send later (#309): the time picker and the Scheduled list in each of their states. The zone and the moment the
		// specimens are drawn at are fixed, so the words are the same on every machine.
		test.describe("scheduled messages", () => {
			test.use({ timezoneId: "Europe/Amsterdam", locale: "en-US" });

			test("the picker in each state, the list in each state, and the line under a composer", async ({
				page,
			}) => {
				await open(page, theme, "scheduled");
				const specimens = page.locator("#workshop-scheduled");
				const pickers = specimens.locator('[data-specimen-part="picker"]');
				const frame = (name: string) => pickers.locator(`[data-frame="${name}"]`);

				// Nothing chosen: no time in words, and no choice pressed.
				await expect(frame("empty").getByRole("button", { pressed: true })).toHaveCount(0);
				await expect(frame("empty").getByTestId("schedule-preview")).toHaveCount(0);
				// A quick choice says when it goes out; "At…" shows its date and time.
				await expect(
					frame("quick").getByRole("button", { name: /Tomorrow morning/ }),
				).toHaveAttribute("aria-pressed", "true");
				await expect(frame("quick").getByTestId("schedule-preview")).toHaveText(
					"Goes out Tomorrow at 09:00.",
				);
				await expect(frame("custom").getByLabel("Date")).toHaveValue("2026-12-18");
				await expect(frame("custom").getByLabel("Time")).toHaveValue("14:30");
				// A time that cannot work is said in words, on its fields.
				await expect(frame("error").getByRole("alert")).toHaveText(
					"Pick a time at least 1 minute from now.",
				);
				await expect(frame("error").getByLabel("Date")).toHaveAttribute("aria-invalid", "true");
				// Editing starts with the message's text.
				await expect(frame("edit").getByRole("textbox", { name: "Message" })).toHaveValue(
					/^The usage limit has reset/,
				);
				// On a phone: the sheet, its buttons under the fields.
				const sheet = frame("phone").locator('[data-place="sheet"]');
				await expect(sheet.getByRole("button", { name: /In 3 hours/ })).toHaveAttribute(
					"aria-pressed",
					"true",
				);
				await expect(sheet.getByRole("button", { name: "Schedule" })).toBeVisible();

				const lists = specimens.locator('[data-specimen-part="list"]');
				const ready = lists.locator('[data-frame="ready"]').getByRole("listitem");
				await expect(ready).toHaveCount(4);
				// The message the hub could not post is first (its time is past): why, in words, and only Cancel.
				const notSent = ready.filter({ hasText: "Not sent." });
				await expect(notSent).toHaveCount(1);
				await expect(notSent).toContainText(
					"The hub was down at its time and it was more than a day late, so it wasn't sent.",
				);
				await expect(notSent).toContainText("Was for Tue, Dec 15 at 09:00");
				await expect(
					notSent.getByRole("button", { name: "Cancel and erase the text" }),
				).toBeVisible();
				for (const action of ["Edit", "Reschedule", "Send now"]) {
					await expect(notSent.getByRole("button", { name: action })).toHaveCount(0);
				}
				const first = ready.filter({ hasText: "Retry queue: two retries finish together" }).filter({
					hasText: "Today at 15:02",
				});
				await expect(first).toContainText("#dev");
				await expect(first).toContainText("Today at 15:02 · in 4 h");
				await expect(first).toHaveAttribute("aria-current", "true");
				await expect(
					ready.filter({ hasText: "New thread" }).filter({ hasText: "Tomorrow" }),
				).toHaveCount(1);
				await expect(ready.filter({ hasText: "Mon, Dec 21 at 09:00" })).toHaveCount(1);
				for (const action of ["Edit", "Reschedule", "Send now", "Cancel"]) {
					await expect(first.getByRole("button", { name: action })).toBeVisible();
				}
				await expect(lists.locator('[data-frame="empty"]')).toContainText("Nothing scheduled.");
				await expect(lists.locator('[data-frame="loading"]')).toContainText(
					"Loading your scheduled messages…",
				);
				const failed = lists.locator('[data-frame="failed"]');
				await expect(failed.getByRole("alert")).toHaveText(
					"Couldn't load your scheduled messages.",
				);
				await expect(failed.getByRole("button", { name: "Try again" })).toBeVisible();

				await expect(specimens.getByTestId("scheduled-line")).toContainText(
					"Scheduled (2)Next: Today at 15:02View",
				);
			});

			// One shot per part (the section is taller than the viewport), as the New thread's.
			for (const part of ["picker", "list", "line"]) {
				test(`scheduled messages: the ${part} as they look`, async ({ page }, info) => {
					await open(page, theme, "scheduled", part);
					const target = page.locator(`#workshop-scheduled [data-specimen-part="${part}"]`);
					await expect(target).toBeVisible();
					await animationsDone(page);
					await shoot(target, `workshop-scheduled-${part}-${theme}.png`, info);
				});
			}
		});

		// Designs (#786, ADR-0039): the design@1 card with its live previews, a tile in each state and the full-size view. The
		// sample designs are `data:` pages in sandboxed frames: no request leaves the workshop.
		test.describe("designs", () => {
			test("the card's previews run, every state is drawn, and the full-size view shows its frames", async ({
				page,
			}) => {
				await open(page, theme, "designs");
				const specimens = page.locator("#workshop-designs");
				const card = specimens.locator('[data-specimen-part="card"]');
				// The previews run only while on screen: the card is far down the page.
				await card.scrollIntoViewIfNeeded();
				await expect(card.locator("[data-design-tile]")).toHaveCount(3);
				for (const name of ["A · Roomy", "B · Compact", "C · Tabs"]) {
					await expect(
						card
							.frameLocator(`iframe[title="Preview of ${name}"]`)
							.getByRole("heading", { name: "Uploads" }),
					).toBeAttached();
				}
				await expect(card.locator("iframe")).toHaveCount(3);
				for (const frame of await card.locator("iframe").all()) {
					await expect(frame).toHaveAttribute("sandbox", "allow-scripts");
				}

				const states = specimens.locator('[data-specimen-part="states"]');
				await expect(states.locator('[data-state="loading"]')).toContainText("Loading the design…");
				await expect(states.locator('[data-state="failed"]')).toContainText(
					"Couldn't load this design.",
				);
				const withdrawn = states.locator('[data-state="withdrawn"]');
				await expect(withdrawn).toContainText("Withdrawn");
				await expect(states.locator("iframe")).toHaveCount(0);

				const viewers = specimens.locator('[data-specimen-part="viewer"]');
				await expect(viewers.locator('[data-frame="desktop"]')).toContainText("A · Roomy");
				await expect(
					viewers.locator('[data-frame="phone"]').locator("[data-design-frame]"),
				).toHaveCount(1);
				const compare = viewers.locator('[data-frame="compare"]');
				await expect(compare.locator("[data-design-frame]")).toHaveCount(2);
				await expect(compare.getByRole("button", { name: "Compare", pressed: true })).toBeVisible();
				await expect(viewers.locator('[data-frame="withdrawn"]')).toContainText(
					"This design was withdrawn by its author.",
				);
				await expect(
					viewers
						.frameLocator('iframe[title="B · Compact · Version 2"]')
						.getByRole("button", { name: "Show failed only" }),
				).toBeVisible();
			});

			// One shot per part (the section is taller than the viewport).
			for (const part of ["card", "states", "viewer"]) {
				test(`designs: the ${part} as they look`, async ({ page }, info) => {
					await open(page, theme, "designs", part);
					const target = page.locator(`#workshop-designs [data-specimen-part="${part}"]`);
					await target.scrollIntoViewIfNeeded();
					await expect(target).toBeVisible();
					if (part !== "states") {
						await expect(
							target.frameLocator("iframe").first().getByRole("heading", { name: "Uploads" }),
						).toBeVisible();
					}
					await animationsDone(page);
					await shoot(target, `workshop-designs-${part}-${theme}.png`, info);
				});
			}
		});

		// The diff view (#443, ADR-0036): the diff@1 card, the tree and stream, the panel, the collapsed files and a phone's
		// width, from the live views with the fixtures (the hub's own JSON). Highlighting loads lazily: a shot waits for it.
		test.describe("diffs", () => {
			const specimens = (page: Page) => page.locator("#workshop-diffs");

			test("the card, the tree and stream, the panel, the collapsed files and the phone's layout are drawn", async ({
				page,
			}) => {
				await open(page, theme, "diffs");
				await specimens(page).scrollIntoViewIfNeeded();
				const card = specimens(page).locator('[data-specimen-part="card"]');
				await expect(card.getByRole("button", { name: "Open diff" })).toBeVisible();
				await expect(card).toContainText("+ 3 more files, 2 collapsed");

				const tree = specimens(page).locator('[data-specimen-part="tree"]');
				await expect(tree.getByRole("navigation", { name: "Files" })).toBeVisible();
				await expect(
					tree
						.getByRole("navigation", { name: "Files" })
						.getByRole("heading", { name: "Collapsed · 2" }),
				).toBeVisible();
				await expect(tree.getByRole("img", { name: "Viewed" })).toHaveCount(1);
				await expect(tree.getByRole("group", { name: "Layout" })).toBeVisible();

				const panel = specimens(page).locator('[data-specimen-part="panel"]');
				await expect(panel.getByRole("navigation", { name: "Jump to a file" })).toBeVisible();
				await expect(panel.getByRole("group", { name: "Layout" })).toHaveCount(0);

				const collapsed = specimens(page).locator('[data-specimen-part="collapsed"]');
				await expect(collapsed).toContainText("Binary file");
				await expect(collapsed).toContainText("Large file · 4812 lines not shown");
				await expect(collapsed).toContainText("Excluded by its author");

				// A pull request from GitHub (#445): a file withheld by the secret guard, a large file with its link, the files
				// not listed, the newer version a push made, and the hub as the author.
				const github = specimens(page).locator('[data-specimen-part="github"]');
				await expect(github).toContainText("Posted by Hub");
				await expect(github).toContainText("acme/web-app#812");
				await expect(
					github.locator('[data-diff-file="config/prod.ts"] [data-diff-note]'),
				).toHaveText("Withheld: a secret was detected");
				await expect(github.getByRole("link", { name: "View on GitHub" })).toHaveAttribute(
					"href",
					"https://github.com/acme/web-app/pull/812/files#diff-3f9a1c",
				);
				await expect(github.locator('[data-diff-banner="omitted"]')).toContainText(
					"20 more files are not listed here.",
				);
				await expect(github.locator('[data-diff-banner="newer"]')).toContainText("v2");

				const phone = specimens(page).locator('[data-specimen-part="phone"]');
				await expect(phone.getByRole("navigation", { name: "Files" })).toHaveCount(0);
				await expect(phone.getByRole("navigation", { name: "Jump to a file" })).toBeVisible();

				// Commenting (#444): the box under two picked lines, and a thread under a line with a note of v1's comment.
				const commenting = specimens(page).locator('[data-specimen-part="comment-box"]');
				const composing = commenting.getByRole("region", {
					name: "Lines 9–10 of src/jobs/retry.ts",
				});
				await expect(composing.getByRole("textbox", { name: "Your comment" })).toHaveValue(
					/^Why is the delay capped here\?/,
				);
				await expect(
					composing.getByRole("button", { name: "Ask my agent about this" }),
				).toBeEnabled();
				await expect(composing.getByRole("button", { name: "Comment", exact: true })).toBeEnabled();
				const threaded = specimens(page).locator('[data-specimen-part="inline-thread"]');
				const inline = threaded.getByRole("region", { name: "Comments on Line 9" });
				await expect(inline.getByRole("article")).toHaveCount(2);
				await expect(threaded.getByRole("link", { name: "1 comment on v1" })).toBeVisible();
				const onPhone = specimens(page).locator('[data-specimen-part="phone-comments"]');
				await expect(onPhone.getByRole("region", { name: "Comments on Line 9" })).toBeVisible();
				await expect(
					onPhone.getByRole("region", { name: "Line 11 of src/jobs/retry.ts" }),
				).toBeVisible();

				// Comparing (#849): what the push changed, the way back and the line on comments; the hub's refusal in place.
				const comparing = specimens(page).locator('[data-specimen-part="compare"]');
				const notice = comparing.locator('[data-diff-comparison="header"]');
				await expect(notice).toContainText("Changes since v1");
				await expect(notice.getByRole("link", { name: "Show v2 in full" })).toBeVisible();
				await expect(notice).toContainText("Comments stay on their versions");
				await expect(comparing.getByRole("navigation", { name: "Versions" })).toContainText(
					"v1 → v2",
				);
				await expect(comparing.getByRole("button", { name: "Compare with v1" })).toBeVisible();
				await expect(comparing.locator("[data-diff-select]")).toHaveCount(0);
				const refused = specimens(page).locator('[data-specimen-part="compare-problem"]');
				await expect(refused.locator('[data-diff-comparison="problem"]')).toContainText(
					"The hub can't compare these versions.",
				);
				await expect(refused.locator("code")).toHaveText("hub diff post --range b7c1e09..0e5a7c9");
				await expect(refused.getByRole("button", { name: "Copy the command" })).toBeVisible();
				const comparingOnPhone = specimens(page).locator('[data-specimen-part="compare-phone"]');
				await expect(comparingOnPhone.getByRole("button", { name: "Try again" })).toBeVisible();
			});

			for (const part of [
				"card",
				"tree",
				"panel",
				"collapsed",
				"github",
				"phone",
				"comment-box",
				"inline-thread",
				"phone-comments",
				"compare",
				"compare-problem",
				"compare-phone",
			]) {
				test(`diffs: the ${part} as they look`, async ({ page }, info) => {
					await open(page, theme, "diffs", part);
					const target = specimens(page).locator(`[data-specimen-part="${part}"]`);
					await target.scrollIntoViewIfNeeded();
					await expect(target).toBeVisible();
					await expect(target.locator('table[data-highlighted="false"]')).toHaveCount(0);
					await animationsDone(page);
					await shoot(target, `workshop-diffs-${part}-${theme}.png`, info);
				});
			}
		});

		// Get started, the proof steps (#800): each step ✓ and ✗, the test message's stages and a stall for each reason,
		// All set, and a phone's width. The moment they are drawn at is fixed, so "last seen" reads the same everywhere.
		test.describe("onboarding proof", () => {
			test("every step in each state, the stages, one stall per reason, All set and the phone's width", async ({
				page,
			}) => {
				await open(page, theme, "onboarding");
				const specimens = page.locator("#workshop-onboarding");
				const frame = (part: string, name: string) =>
					specimens.locator(`[data-specimen-part="${part}"] [data-frame="${name}"]`);

				// Set up your machine: the one command and both facts ✗, then ✓ with no command.
				const machineTodo = frame("machine", "fresh");
				await expect(machineTodo.locator('[data-step="machine"]')).toHaveAttribute(
					"data-state",
					"todo",
				);
				await expect(machineTodo).toContainText("curl -fsSL https://hub.acme.test/install | sh");
				await expect(machineTodo.locator('[data-ok="false"]')).toHaveCount(2);
				const machineDone = frame("machine", "ready");
				await expect(machineDone.locator('[data-step="machine"]')).toHaveAttribute(
					"data-state",
					"done",
				);
				await expect(machineDone).not.toContainText("curl -fsSL");
				await expect(machineDone.locator('[data-ok="true"]')).toHaveCount(2);

				// Your agent is running: to do, ✗ with two fixes, ✗ offline, ✓.
				await expect(frame("agent", "fresh")).toContainText("Not seen yet");
				const checks = frame("agent", "broken");
				await expect(checks.locator('[data-step="agent"]')).toHaveAttribute(
					"data-state",
					"problem",
				);
				await expect(checks.locator('[data-ok="false"]')).toHaveCount(2);
				await expect(checks).toContainText("hub update");
				await expect(checks).toContainText("hub skill install");
				const offline = frame("agent", "offline");
				await expect(offline).toContainText("Offline");
				await expect(offline).toContainText("Last seen 14 min ago");
				await expect(offline).toContainText("hub daemon start");
				const running = frame("agent", "ready");
				await expect(running.locator('[data-step="agent"]')).toHaveAttribute("data-state", "done");
				await expect(running).toContainText("Online");
				await expect(running).toContainText("adam-laptop · pi");

				// Test it: the field, the four stages, and a stall for each reason.
				await expect(frame("test", "compose").getByRole("textbox")).toHaveValue(
					/^Hi! This is my first/,
				);
				await expect(
					frame("test", "compose").getByRole("button", { name: "Send to your agent" }),
				).toBeVisible();
				const stage = (name: string, key: string) =>
					frame("test", name).locator(`[data-stage="${key}"]`);
				await expect(stage("waiting", "waiting_for_machine")).toHaveAttribute(
					"data-state",
					"current",
				);
				await expect(stage("picked-up", "picked_up")).toContainText("Picked up by adam-laptop");
				await expect(stage("picked-up", "picked_up")).toHaveAttribute("data-state", "current");
				await expect(stage("working", "working")).toHaveAttribute("data-state", "current");
				await expect(stage("answered", "answered")).toContainText("Answered in 4 s");
				await expect(stage("answered", "answered")).toHaveAttribute("data-state", "done");
				const stall = (name: string) => frame("test", name).getByRole("alert");
				await expect(stall("stall-offline")).toContainText("Your machine is offline");
				await expect(stall("stall-offline")).toContainText("hub daemon status");
				await expect(stage("stall-offline", "waiting_for_machine")).toHaveAttribute(
					"data-state",
					"stalled",
				);
				await expect(stall("stall-failed")).toContainText("Your agent's session failed");
				await expect(stall("stall-failed")).toContainText("no API key for the model");
				await expect(stage("stall-failed", "working")).toHaveAttribute("data-state", "stalled");
				await expect(stall("stall-limit")).toContainText("Your agent hit a usage limit");
				await expect(
					stall("stall-limit").getByRole("link", { name: "Open your inbox" }),
				).toBeVisible();

				// All set, and the phone's width.
				const allSet = frame("all-set", "all-set");
				await expect(allSet).toContainText("You're all set");
				await expect(allSet).toContainText("Your agent answers you from your own machine.");
				await expect(allSet).toContainText("0.4.0");
				const phone = frame("all-set", "phone");
				expect((await phone.boundingBox())?.width).toBeLessThanOrEqual(352);
				await expect(phone.getByRole("alert")).toContainText("Your agent's session failed");
			});

			// One shot per part (the section is taller than the viewport).
			for (const part of ["machine", "agent", "test", "all-set"]) {
				test(`onboarding proof: the ${part} specimens as they look`, async ({ page }, info) => {
					await open(page, theme, "onboarding", part);
					const target = page.locator(`#workshop-onboarding [data-specimen-part="${part}"]`);
					await target.scrollIntoViewIfNeeded();
					await expect(target).toBeVisible();
					await animationsDone(page);
					await shoot(target, `workshop-onboarding-${part}-${theme}.png`, info);
				});
			}
		});

		// Your machines (#813): a machine's row online, offline, outdated, with a failing check and with no machine, and a
		// phone's width. The row shows what the hub says (✓ and ✗ with their fixes); none is decided here.
		test.describe("machines", () => {
			test("a row in each state, the fixes, no machine and the phone's width", async ({ page }) => {
				await open(page, theme, "machines");
				const specimens = page.locator("#workshop-machines");
				const frame = (name: string) => specimens.locator(`[data-frame="${name}"]`);

				const online = frame("online");
				await expect(online).toContainText("adam-laptop");
				await expect(online).toContainText("idle");
				await expect(online.locator("[data-machine-version]")).toHaveText("hub 0.4.0");
				// Every check passes: one quiet line, not four.
				await expect(online.locator('[data-ok="true"]')).toHaveCount(1);
				await expect(online.locator('[data-ok="true"]')).toContainText("All checks pass");
				await expect(online.locator('[data-ok="false"]')).toHaveCount(0);

				const offline = frame("offline");
				await expect(offline).toContainText("offline");
				await expect(offline).toContainText("last seen");
				await expect(offline).toContainText("hub daemon start");

				const outdated = frame("outdated");
				await expect(outdated.locator("[data-machine-version]")).toHaveText("hub 0.3.5");
				await expect(outdated.locator('[data-fact="versions"]')).toHaveAttribute(
					"data-ok",
					"false",
				);
				await expect(outdated).toContainText("hub 0.3.5 is older than this hub (0.4.0)");
				await expect(outdated).toContainText("hub update");

				const failing = frame("failing");
				await expect(failing.locator('[data-ok="false"]')).toHaveCount(2);
				await expect(failing).toContainText("claude-code isn't on the daemon's PATH");
				await expect(failing).toContainText("hub skill install");
				await expect(failing).toContainText("keeping awake");

				// Nothing the hub didn't say: no version line, no checks.
				const unreported = frame("unreported");
				await expect(unreported).toContainText("adam-old");
				await expect(unreported.locator("[data-machine-version]")).toHaveCount(0);
				await expect(unreported.getByRole("list", { name: "Checks on your machine" })).toHaveCount(
					0,
				);

				await expect(frame("none")).toContainText("No runner yet.");
				await expect(frame("none")).toContainText("hub daemon start");

				const phone = frame("phone");
				expect((await phone.boundingBox())?.width).toBeLessThanOrEqual(352);
				await expect(phone).toContainText("hub skill install");
			});

			// One shot per part (the section is taller than the viewport).
			for (const part of ["rows", "phone"]) {
				test(`machines: the ${part} specimens as they look`, async ({ page }, info) => {
					await open(page, theme, "machines", part);
					const target = page.locator(`#workshop-machines [data-specimen-part="${part}"]`);
					await target.scrollIntoViewIfNeeded();
					await expect(target).toBeVisible();
					await animationsDone(page);
					await shoot(target, `workshop-machines-${part}-${theme}.png`, info);
				});
			}
		});

		// The Markdown editor (ADR-0040, #820): its states with the rich field drawn, the textarea alone, and a phone's width.
		// The behaviour is in markdown-editor.spec.ts; here it is how it looks and how big its buttons are.
		test.describe("markdown editor", () => {
			test("the states: empty, a message, disabled and the textarea alone", async ({
				page,
			}, info) => {
				await open(page, theme, "markdown-editor", "states");
				const states = page.locator('#workshop-markdown-editor [data-specimen-part="states"]');
				for (const state of ["empty", "message", "disabled"]) {
					await expect(
						states.locator(`[data-state="${state}"] [data-markdown-editor]`),
					).toHaveAttribute("data-implementation", "rich");
				}
				await expect(
					states.locator('[data-state="textarea"] [data-markdown-editor]'),
				).toHaveAttribute("data-implementation", "textarea");
				const message = states.locator('[data-state="message"]');
				await expect(message.getByRole("textbox", { name: "Message" }).locator("h2")).toHaveText(
					"Plan for #812",
				);
				await expect(
					message.getByRole("textbox", { name: "Message" }).locator("pre"),
				).toBeVisible();
				await page.evaluate(() => document.fonts.ready);
				await animationsDone(page);
				await shoot(states, `workshop-markdown-editor-states-${theme}.png`, info);
			});

			test("on a phone the toolbar is below the field, its buttons are 44px and it scrolls sideways", async ({
				page,
			}, info) => {
				await open(page, theme, "markdown-editor", "phone");
				await page.setViewportSize({ width: 390, height: 844 });
				const phone = page.locator('#workshop-markdown-editor [data-state="phone"]');
				await expect(phone.locator("[data-markdown-editor]")).toHaveAttribute(
					"data-implementation",
					"rich",
				);
				const toolbar = phone.getByRole("toolbar", { name: "Formatting" });
				const field = phone.getByRole("textbox", { name: "Message" });
				const buttons = toolbar.getByRole("button");
				await expect(buttons).toHaveCount(10);
				for (const name of ["Bold", "Link", "Code block", "New paragraph"]) {
					const box = await toolbar.getByRole("button", { name }).boundingBox();
					expect(box?.height, name).toBeGreaterThanOrEqual(44);
					expect(box?.width, name).toBeGreaterThanOrEqual(44);
				}
				const [toolbarBox, fieldBox] = [await toolbar.boundingBox(), await field.boundingBox()];
				expect(toolbarBox?.y).toBeGreaterThan((fieldBox?.y ?? 0) + (fieldBox?.height ?? 0) - 1);
				const frame = await phone.locator("[data-markdown-editor]").boundingBox();
				expect(frame?.width).toBeLessThanOrEqual(390);
				await page.evaluate(() => document.fonts.ready);
				await animationsDone(page);
				await shoot(phone, `workshop-markdown-editor-phone-${theme}.png`, info);
			});
		});

		// Org settings (ADR-0035): the form named, with people who no longer match, with the lists set by the environment,
		// with no name and no list, with a refused save, and at a phone's width. The hub decides every source and count.
		test.describe("org", () => {
			test("the form in each state: sources, read-only lists, the notice, the refusal and the phone's width", async ({
				page,
			}) => {
				await open(page, theme, "org");
				const specimens = page.locator("#workshop-org");
				const frame = (name: string) => specimens.locator(`[data-frame="${name}"]`);

				const named = frame("named");
				await expect(named.getByRole("textbox", { name: "Name" })).toHaveValue("Acme");
				await expect(named.locator('[data-source="database"]')).toHaveCount(3);
				await expect(
					named.getByRole("button", { name: "Remove the domain acme.test" }),
				).toBeVisible();
				await expect(named.getByRole("button", { name: "Save" })).toBeDisabled();
				await expect(named.getByText("no longer match")).toHaveCount(0);

				await expect(frame("unmatched")).toContainText("3 active people no longer match the list.");
				await expect(
					frame("unmatched").getByRole("link", { name: "Open the members" }),
				).toBeVisible();

				const locked = frame("locked");
				await expect(locked.locator('[data-source="env"]')).toHaveCount(2);
				await expect(locked).toContainText("Set by the server's environment");
				await expect(locked.getByRole("button", { name: /^Remove/ })).toHaveCount(0);
				await expect(locked.getByRole("textbox", { name: /^Add an allowed/ })).toHaveCount(0);
				await expect(locked.getByRole("button", { name: "Save" })).toBeEnabled();

				const unlimited = frame("open");
				await expect(unlimited.locator('[data-source="default"]')).toHaveCount(3);
				await expect(unlimited).toContainText("Nothing limits who may join yet");

				const refused = frame("refused");
				await expect(refused).toContainText("Use a domain such as acme.test, without the @.");
				await expect(refused.getByRole("alert")).toContainText(
					"would no longer admit your own email",
				);
				await expect(refused.getByRole("alert")).toContainText("Add your own email address");

				const phone = frame("phone");
				expect((await phone.boundingBox())?.width).toBeLessThanOrEqual(352);
				await expect(phone.getByRole("textbox", { name: "Name" })).toBeVisible();
			});

			// One shot per part (the section is taller than the viewport).
			for (const part of ["forms", "phone"]) {
				test(`org: the ${part} specimens as they look`, async ({ page }, info) => {
					await open(page, theme, "org", part);
					const target = page.locator(`#workshop-org [data-specimen-part="${part}"]`);
					await target.scrollIntoViewIfNeeded();
					await expect(target).toBeVisible();
					await animationsDone(page);
					await shoot(target, `workshop-org-${part}-${theme}.png`, info);
				});
			}
		});

		// On a phone (#673) the menu's sheet is as tall as its items, and a long one stops at 70% of the screen and scrolls.
		test("a menu's sheet fits its items on a phone, and a long one scrolls", async ({
			page,
		}, info) => {
			await open(page, theme, "components");
			const workshop = page.locator("#workshop");
			await page.setViewportSize({ width: 390, height: 844 });
			await workshop.getByRole("button", { name: "Actions for Bob" }).click();
			const sheet = page.getByRole("dialog", { name: "Actions for Bob" });
			await expect(sheet.getByRole("button", { name: "Stop session" })).toBeVisible();
			await page.mouse.move(0, 0); // no item under the pointer in the screenshots
			await animationsDone(page);
			expect((await sheet.boundingBox())?.height).toBeLessThan(844 * 0.4);
			await shoot(sheet, `workshop-menu-sheet-${theme}.png`, info);
			await page.keyboard.press("Escape");
			await expect(sheet).toBeHidden();

			await workshop.getByRole("button", { name: "Actions for the release" }).click();
			const long = page.getByRole("dialog", { name: "Actions for the release" });
			await expect(long.getByRole("button", { name: "Action 1", exact: true })).toBeVisible();
			await page.mouse.move(0, 0);
			await animationsDone(page);
			const longBox = await long.boundingBox();
			expect(longBox?.height).toBeLessThanOrEqual(Math.ceil(844 * 0.7));
			expect(Math.round((longBox?.y ?? 0) + (longBox?.height ?? 0))).toBe(844);
			const last = long.getByRole("button", { name: "Action 16" });
			await expect(last).not.toBeInViewport();
			await shoot(long, `workshop-menu-sheet-long-${theme}.png`, info);
			await last.scrollIntoViewIfNeeded();
			await expect(last).toBeInViewport();
			// The title stays: only the items scroll.
			await expect(long.locator("p", { hasText: "Actions for the release" })).toBeInViewport();
			await last.click();
			await expect(long).toBeHidden();
		});

		test("overlays open, are reachable by keyboard and close again", async ({ page }, info) => {
			await open(page, theme, "components");
			const workshop = page.locator("#workshop");

			await workshop.getByRole("button", { name: "Open dialog" }).click();
			const dialog = page.getByRole("dialog", { name: "Stop this session?" });
			await expect(dialog).toBeVisible();
			await shoot(dialog, `workshop-dialog-${theme}.png`, info, `214-workshop-dialog-${theme}.png`);
			await page.keyboard.press("Escape");
			await expect(dialog).toBeHidden();

			// The form dialog: wider, with a value to copy and a file to pick (the Connect dialog's parts).
			await workshop.getByRole("button", { name: "Open form dialog" }).click();
			const formDialog = page.getByRole("dialog", { name: "Connect a service" });
			await expect(formDialog.getByRole("textbox", { name: "Webhook URL" })).toBeVisible();
			await expect(formDialog.getByRole("button", { name: "Copy the webhook URL" })).toBeVisible();
			await expect(formDialog.locator('input[type="file"]')).toHaveAttribute("accept", ".pem");
			await page.keyboard.press("Escape");
			await expect(formDialog).toBeHidden();

			await workshop.getByRole("button", { name: "Open menu" }).click();
			const menu = page.getByRole("menu");
			await expect(menu.getByRole("menuitem", { name: /Open thread/ })).toBeVisible();
			await expect(menu.getByRole("menuitem", { name: /Not available/ })).toHaveAttribute(
				"aria-disabled",
				"true",
			);
			await shoot(menu, `workshop-menu-${theme}.png`, info, `214-workshop-menu-${theme}.png`);
			await page.keyboard.press("Escape");
			await expect(menu).toBeHidden();

			// The menu as a sheet (phone): a bottom sheet of 44px items that closes when one is chosen.
			await workshop.getByRole("button", { name: "Actions for Bob" }).click();
			const sheet = page.getByRole("dialog", { name: "Actions for Bob" });
			await expect(sheet.getByRole("button", { name: "Open thread" })).toBeVisible();
			await sheet.getByRole("button", { name: "Open thread" }).click();
			await expect(sheet).toBeHidden();

			// The diagram viewer: full screen, the drawing fitted, in this theme.
			await page.setViewportSize({ width: 1280, height: 800 });
			await workshop.getByRole("button", { name: "Open diagram viewer" }).click();
			const viewer = page.getByRole("dialog", { name: "Diagram" });
			await expect(viewer).toBeVisible();
			await expect(viewer.getByRole("application")).toHaveAttribute("data-ready", "true");
			await expect(viewer.getByRole("status", { name: "Zoom" })).toHaveText(/%$/);
			await shoot(viewer, `workshop-viewer-${theme}.png`, info, `551-viewer-${theme}.png`);
			await page.keyboard.press("Escape");
			await expect(viewer).toBeHidden();
			await page.setViewportSize({ width: 1440, height: 4000 });

			await workshop.getByRole("combobox", { name: "Select" }).first().click();
			const listbox = page.getByRole("listbox");
			await expect(listbox.getByRole("option")).toHaveCount(3);
			await shoot(listbox, `workshop-select-${theme}.png`, info);
			await page.keyboard.press("Escape");

			await workshop.getByRole("button", { name: "Open popover" }).click();
			await expect(page.getByText("A popover holds a little more")).toBeVisible();
			await page.keyboard.press("Escape");

			await workshop.getByRole("button", { name: "Hover or focus me" }).focus();
			await expect(page.getByText("Opens the command centre")).toBeVisible();
		});
	});
}

test("the workshop exists only in the dev server and the e2e build", async ({ page }) => {
	await mockSession(page);
	await mockServerInfo(page);
	await mockEventStream(page);
	await page.goto("/workshop");
	// This build has it (VITE_WORKSHOP=1); a release build routes /workshop to "not found" (see app/router.tsx).
	await expect(page.getByRole("heading", { level: 1, name: "Component workshop" })).toBeVisible();
});

// The command centre's drill-down (#403): the demo views, local items filtered by the command centre and server items that
// answer after a delay, with an accessory, a detail pane and every state.
test.describe("the command centre drill-down demo", () => {
	const palette = (page: Page) => page.getByRole("dialog", { name: "Command centre" });
	const box = (page: Page) =>
		palette(page).getByRole("combobox", { name: "Search actions and places" });

	async function openDemo(page: Page, name: RegExp, theme: (typeof themes)[number] = "light") {
		await open(page, theme, "drilldown");
		await page.setViewportSize({ width: 1440, height: 900 });
		const section = page.locator("#workshop-drilldown");
		await expect(
			section.getByRole("heading", { level: 2, name: "Command centre view" }),
		).toBeVisible();
		await section.getByRole("button", { name }).click();
		await expect(palette(page)).toBeVisible();
		await expect(box(page)).toBeFocused();
	}

	test("local items: the command centre filters them as you type, with a detail pane; Esc goes back to the root, then closes", async ({
		page,
	}) => {
		await openDemo(page, /Open the view with local items/);
		const rows = palette(page).getByRole("option");
		await expect(palette(page).getByText("Local", { exact: true })).toBeVisible();
		await expect(rows).toHaveCount(6);
		await expect(palette(page).getByRole("region", { name: "The highlighted item" })).toContainText(
			"Harbour",
		);

		await page.keyboard.type("lan");
		await expect(rows).toHaveCount(1);
		await expect(rows.first()).toContainText("Lantern");
		await expect(palette(page).getByRole("region", { name: "The highlighted item" })).toContainText(
			"Lantern",
		);

		await page.keyboard.type("zzz");
		await expect(palette(page).getByText("Nothing matches “lanzzz”.")).toBeVisible();

		// The root is under the view (#687): Esc goes back to it, and closes from there.
		await page.keyboard.press("Escape");
		await expect(palette(page).getByText("Local", { exact: true })).toBeHidden();
		await expect(box(page)).toHaveValue("");
		await page.keyboard.press("Escape");
		await expect(palette(page)).toBeHidden();
	});

	test("server items: idle, loading, answered, nothing found and failing, with an accessory", async ({
		page,
	}) => {
		await openDemo(page, /Open the view with server items/);
		await expect(
			palette(page).getByText("Type a word. The server answers after a moment."),
		).toBeVisible();
		await expect(palette(page).getByText("Try harbour, lantern or meadow.")).toBeVisible();

		await page.keyboard.type("harb");
		await expect(palette(page).getByText("Asking the server…")).toBeVisible();
		await expect(palette(page).getByRole("option")).toHaveCount(1);
		await expect(palette(page).getByRole("option").first()).toContainText("Harbour");

		await page.keyboard.type("zzz");
		await expect(palette(page).getByText("Asking the server…")).toBeVisible();
		await expect(palette(page).getByText("Nothing matches “harbzzz”.")).toBeVisible();

		await box(page).fill("harbour");
		await palette(page).getByRole("combobox", { name: "Server" }).click();
		await page.getByRole("option", { name: "Fails" }).click();
		await expect(palette(page).getByRole("alert")).toHaveText("The server didn't answer.");
	});

	test("the demo reads in light, dark and high contrast", async ({ page }, info) => {
		for (const theme of themes) {
			await openDemo(page, /Open the view with server items/, theme);
			await page.keyboard.type("lan");
			await expect(palette(page).getByRole("option")).toHaveCount(1);
			const body = await page.screenshot();
			await info.attach(`workshop-drilldown-${theme}.png`, { body, contentType: "image/png" });
			if (process.env.DOC_SCREENSHOTS) {
				await page.screenshot({ path: docScreenshotPath(`403-drilldown-${theme}.png`) });
			}
		}
	});
});
