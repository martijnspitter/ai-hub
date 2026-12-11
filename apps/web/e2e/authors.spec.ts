/// <reference lib="dom" />

import type { components } from "../src/shared/api/schema.gen";
// Tell me, my agent, other people and their agents apart (#160): shape, label and badge carry the distinction, the
// unit colour (a person's, shared by their agent) adds to it, and every pairing keeps its contrast in light and dark.
import { expect, type Locator, type Page, test } from "./fixtures";
import {
	anna,
	annasAgent,
	bob,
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
import { screenshotPath } from "./screenshots";

type Actor = components["schemas"]["Actor"];

const bobsAgent: Actor = {
	type: "agent",
	id: "agt_bob",
	handle: "bob/agent",
	display_name: "Bob's agent",
	on_behalf_of: bob,
};
const hub: Actor = { type: "system", id: "sys_hub", handle: "hub", display_name: "Hub" };

const dev = channel("dev");
const root = message("msg_1", "msg_1", anna, "Let's split #160.", "2026-12-01T10:00:00Z");
const messages = [
	root,
	message("msg_2", "msg_1", annasAgent, "I'll take the mapper.", "2026-12-01T10:10:00Z", {
		harness: "claude-code",
		label: "#160 authors",
	}),
	message("msg_3", "msg_1", bob, "I'll review.", "2026-12-01T10:20:00Z"),
	message("msg_4", "msg_1", bobsAgent, "Review queued.", "2026-12-01T10:30:00Z", {
		harness: "pi",
	}),
	message("msg_5", "msg_1", hub, "Bob's agent joined #dev.", "2026-12-01T10:40:00Z"),
];

const pane = (page: Page) => page.getByRole("region", { name: "Thread" });

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockSession(page);
	await mockEventStream(page);
	await mockChannels(page, [dev]);
	await mockChannelThreads(page, dev, [thread(root, 4, "2026-12-01T10:40:00Z")]);
	await mockThread(page, thread(root, 4, "2026-12-01T10:40:00Z"), messages);
});

test("a thread with all four authors shows their shapes, labels and badges", async ({ page }) => {
	await page.goto("/channels/dev/threads/msg_1");

	const me = pane(page).getByRole("article", { name: "You", exact: true });
	const myAgent = pane(page).getByRole("article", { name: "Your agent", exact: true });
	const person = pane(page).getByRole("article", { name: "Bob", exact: true });
	const theirAgent = pane(page).getByRole("article", { name: "Bob's agent · on behalf of Bob" });
	const notice = pane(page).getByRole("article", { name: "Hub" });

	await expect(me.locator("[data-avatar=round]")).toHaveText("A");
	await expect(me.getByText("Agent", { exact: true })).toHaveCount(0);

	await expect(myAgent.locator("[data-avatar=hexagon]")).toHaveCount(1);
	await expect(myAgent.getByText("Agent", { exact: true })).toBeVisible();
	await expect(myAgent).toContainText("claude-code · #160 authors");

	await expect(person.locator("[data-avatar=round]")).toHaveText("B");
	await expect(person).toContainText("@bob");
	await expect(person.getByText("Agent", { exact: true })).toHaveCount(0);

	await expect(theirAgent.locator("[data-avatar=hexagon]")).toHaveCount(1);
	await expect(theirAgent.getByText("Agent", { exact: true })).toBeVisible();
	await expect(theirAgent).toContainText("pi");
	await expect(theirAgent).toContainText("on behalf of Bob");

	await expect(notice.locator("[data-avatar=square]")).toHaveCount(1);

	// A person and their agent are one unit (ADR-0005): the same colour on their rules.
	const rule = (article: Locator) =>
		article.evaluate((element) => getComputedStyle(element).borderLeftColor);
	expect(await rule(myAgent)).toBe(await rule(me));
	expect(await rule(theirAgent)).toBe(await rule(person));
});

for (const colorScheme of ["light", "dark"] as const) {
	test(`author colours keep their contrast (${colorScheme})`, async ({ page }) => {
		await page.emulateMedia({ colorScheme });
		await page.goto("/channels/dev/threads/msg_1");
		await expect(pane(page).getByRole("article")).toHaveCount(messages.length);

		const ratios = await pane(page)
			.getByRole("article")
			.evaluateAll((articles) => {
				const context = document.createElement("canvas").getContext("2d", {
					willReadFrequently: true,
				});
				// Any CSS colour (oklch included) to sRGB, by painting it.
				const rgb = (css: string) => {
					if (!context) {
						throw new Error("no canvas");
					}
					context.clearRect(0, 0, 1, 1);
					context.fillStyle = "#010203";
					context.fillStyle = css;
					if (context.fillStyle === "#010203") {
						throw new Error(`can't paint ${css}`);
					}
					context.fillRect(0, 0, 1, 1);
					return [...context.getImageData(0, 0, 1, 1).data.slice(0, 3)];
				};
				const luminance = (css: string) => {
					const [r = 0, g = 0, b = 0] = rgb(css).map((value) => {
						const c = value / 255;
						return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
					});
					return 0.2126 * r + 0.7152 * g + 0.0722 * b;
				};
				const contrast = (a: string, b: string) => {
					const [light, dark] = [luminance(a), luminance(b)].sort((x, y) => y - x);
					return ((light ?? 0) + 0.05) / ((dark ?? 0) + 0.05);
				};
				const canvas = getComputedStyle(document.body).backgroundColor;
				const style = (element: Element | null) => (element ? getComputedStyle(element) : null);
				return articles.flatMap((article) => {
					const kind = article.getAttribute("data-author");
					if (kind === "system") {
						return [];
					}
					const round = style(article.querySelector("[data-avatar=round]"));
					const hexagon = style(article.querySelector("[data-avatar=hexagon] polygon"));
					const name = style(article.querySelector("header span.font-medium"));
					const badge = [...article.querySelectorAll("header span")].find(
						(span) => span.textContent === "Agent",
					);
					return [
						{
							what: `${kind} rule`,
							ratio: contrast(getComputedStyle(article).borderLeftColor, canvas),
							min: 3,
						},
						...(name
							? [{ what: `${kind} name`, ratio: contrast(name.color, canvas), min: 4.5 }]
							: []),
						...(round
							? [
									{
										what: `${kind} avatar`,
										ratio: contrast(round.backgroundColor, canvas),
										min: 3,
									},
									{
										what: `${kind} initials`,
										ratio: contrast(round.color, round.backgroundColor),
										min: 4.5,
									},
								]
							: []),
						...(hexagon
							? [{ what: `${kind} hexagon`, ratio: contrast(hexagon.fill, canvas), min: 3 }]
							: []),
						...(badge
							? [
									{
										what: `${kind} badge`,
										ratio: contrast(
											getComputedStyle(badge).color,
											getComputedStyle(badge).backgroundColor,
										),
										min: 4.5,
									},
								]
							: []),
					];
				});
			});

		expect(ratios.length).toBeGreaterThanOrEqual(12);
		expect(ratios.filter((check) => check.ratio < check.min)).toEqual([]);
	});
}

// People are tinted, agents untinted and not indented (#657), the hub neutral (#398, variant D): emphasis on top of shape and words.
const themes = ["light", "dark", "high-contrast"] as const;
const viewports = [
	{ name: "desktop", width: 1280, height: 800 },
	{ name: "narrow", width: 390, height: 844 },
] as const;

for (const viewport of viewports) {
	test(`people are tinted, agents plain and not indented, the hub neutral (${viewport.name})`, async ({
		page,
	}) => {
		await page.setViewportSize({ width: viewport.width, height: viewport.height });
		await page.goto("/channels/dev/threads/msg_1");
		const article = (name: string, exact = true) =>
			pane(page).getByRole("article", { name, exact });
		const look = (locator: Locator) =>
			locator.evaluate((element) => {
				const style = getComputedStyle(element);
				const probe = document.createElement("div");
				probe.style.background = "var(--color-surface-person)";
				document.body.append(probe);
				const tint = getComputedStyle(probe).backgroundColor;
				probe.remove();
				return {
					tinted: style.backgroundColor === tint,
					transparent: style.backgroundColor === "rgba(0, 0, 0, 0)",
					indent: Number.parseFloat(style.marginLeft),
				};
			});

		const me = await look(article("You"));
		const person = await look(article("Bob"));
		expect(me.tinted).toBe(true);
		expect(person.tinted).toBe(true);
		expect(person.indent).toBe(0);

		for (const agent of [article("Your agent"), article("Bob's agent · on behalf of Bob", false)]) {
			const seen = await look(agent);
			expect(seen.tinted).toBe(false);
			expect(seen.transparent).toBe(true);
			expect(seen.indent).toBe(0);
			// Never colour alone: the hexagon and the badge stay.
			await expect(agent.locator("[data-avatar=hexagon]")).toHaveCount(1);
			await expect(agent.getByText("Agent", { exact: true })).toBeVisible();
		}

		const notice = await look(article("Hub"));
		expect(notice).toEqual({ tinted: false, transparent: true, indent: 0 });
	});
}

for (const theme of themes) {
	test(`the thread's authors in ${theme}`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await page.goto("/channels/dev/threads/msg_1");
		await expect(pane(page).getByRole("article")).toHaveCount(messages.length);

		const outline = await pane(page)
			.getByRole("article", { name: "Bob", exact: true })
			.evaluate((element) => getComputedStyle(element).outlineStyle);
		expect(outline).toBe(theme === "high-contrast" ? "solid" : "none");
		const agentOutline = await pane(page)
			.getByRole("article", { name: "Your agent", exact: true })
			.evaluate((element) => getComputedStyle(element).outlineStyle);
		expect(agentOutline).toBe("none");

		await page.screenshot({ path: screenshotPath(`398-authors-${theme}.png`) });
		await page.setViewportSize({ width: 390, height: 844 });
		await page.screenshot({ path: screenshotPath(`398-authors-narrow-${theme}.png`) });
	});
}

// Indentation means hierarchy (#657): no message is indented by who wrote it, in a thread or in a list of threads.
const mine = message("msg_a", "msg_a", anna, "A person started this.", "2026-12-01T09:00:00Z");
const theirs = message(
	"msg_b",
	"msg_b",
	annasAgent,
	"An agent started this.",
	"2026-12-01T09:30:00Z",
	{
		harness: "pi",
	},
);

for (const viewport of viewports) {
	test(`every message's unit bar and text start at the same x, in a thread and in a list (${viewport.name})`, async ({
		page,
	}) => {
		await page.setViewportSize({ width: viewport.width, height: viewport.height });
		await mockChannelThreads(page, dev, [
			thread(mine, 2, "2026-12-01T09:10:00Z"),
			thread(theirs, 1, "2026-12-01T09:40:00Z"),
		]);
		const left = (locator: Locator) =>
			locator.evaluate((element) => element.getBoundingClientRect().left);
		const textLeft = (locator: Locator) =>
			locator.evaluate((element) => {
				const text = element.querySelector("p");
				return text ? text.getBoundingClientRect().left : Number.NaN;
			});

		await page.goto("/channels/dev/threads/msg_1");
		const articles = pane(page).getByRole("article");
		await expect(articles).toHaveCount(messages.length);
		const xs = await articles.evaluateAll((elements) =>
			elements.map((element) => element.getBoundingClientRect().left),
		);
		expect(xs.length).toBe(messages.length);
		expect(new Set(xs).size).toBe(1);

		await page.goto("/channels/dev");
		const list = page.getByRole("list", { name: "Messages" });
		const rows = list.getByRole("listitem");
		const person = rows.filter({ hasText: "A person started this." });
		const agent = rows.filter({ hasText: "An agent started this." });
		await expect(rows).toHaveCount(2);
		const personBar = await left(person.getByRole("article"));
		const agentBar = await left(agent.getByRole("article"));
		expect(agentBar).toBe(personBar);
		for (const row of [person, agent]) {
			const text = await textLeft(row.getByRole("article"));
			const footer = await left(row.locator("footer a").first());
			expect(footer).toBe(text);
		}
	});
}
