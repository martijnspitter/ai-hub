import { expect, test } from "@playwright/test";
import { mockEventStream, mockServerInfo, mockSession } from "./hub-mocks";

test.beforeEach(async ({ page }) => {
	await mockSession(page);
	await mockServerInfo(page);
	await mockEventStream(page);
});

test("the shell opens on the me level and lists every level", async ({ page }) => {
	await page.goto("/");

	await expect(page).toHaveURL(/\/me$/);
	await expect(page.getByRole("heading", { level: 1, name: "Me & my agent" })).toBeVisible();
	const levels = page.getByRole("navigation", { name: "Levels" }).getByRole("link");
	await expect(levels).toHaveText([
		"Me & my agent",
		"Direct",
		"Teamslater",
		"Channels",
		"Overviewlater",
		"Inboxlater",
	]);
});

test("navigating between levels", async ({ page }) => {
	await page.goto("/me");
	const nav = page.getByRole("navigation", { name: "Levels" });

	await nav.getByRole("link", { name: "Direct" }).click();
	await expect(page).toHaveURL(/\/direct$/);
	await expect(page.getByRole("heading", { level: 1, name: "Direct conversations" })).toBeVisible();

	await nav.getByRole("link", { name: /Teams/ }).click();
	await expect(page.getByText("This level arrives in a later slice.")).toBeVisible();

	await nav.getByRole("link", { name: "Channels" }).click();
	await expect(page.getByRole("heading", { level: 1, name: "Channels" })).toBeVisible();
	await expect(nav.getByRole("link", { name: "Channels" })).toHaveAttribute("aria-current", "page");
});

test("unknown paths show a way back", async ({ page }) => {
	await page.goto("/nope");

	await expect(
		page.getByRole("heading", { level: 1, name: "There's nothing here." }),
	).toBeVisible();
	await page.getByRole("link", { name: "Go to Me & my agent" }).click();
	await expect(page).toHaveURL(/\/me$/);
});
