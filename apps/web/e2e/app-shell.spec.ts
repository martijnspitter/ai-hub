import { expect, test } from "@playwright/test";
import { mockEventStream, mockServerInfo, mockSession } from "./hub-mocks";

test.beforeEach(async ({ page }) => {
	await mockSession(page);
	await mockServerInfo(page);
	await mockEventStream(page);
});

test("the shell opens on your work in progress, conversations first", async ({ page }) => {
	await page.goto("/");

	await expect(page).toHaveURL(/\/$/);
	await expect(page.getByRole("heading", { level: 1, name: "Work in progress" })).toBeVisible();
	await page
		.getByRole("navigation", { name: "Levels" })
		.getByRole("link", { name: "My agent" })
		.click();
	await expect(page).toHaveURL(/\/me$/);
	await expect(page.getByRole("heading", { level: 1, name: "My agent" })).toBeVisible();
	await expect(
		page.getByText("Say hello to your agent. It answers here, from your machine."),
	).toBeVisible();
	const levels = page.getByRole("navigation", { name: "Levels" });
	await expect(levels.getByRole("link", { name: "My agent" })).toHaveAttribute(
		"aria-current",
		"page",
	);
	// Teams and Overview have no sidebar entry until they have a feature (their routes stay).
	await expect(levels.getByRole("link")).toHaveText([
		"Inbox",
		"Work in progress",
		"My agent",
		"Sessions",
	]);
	await expect(page.getByRole("link", { name: /Teams|Overview/ })).toHaveCount(0);
});

test("navigating between levels", async ({ page }) => {
	await page.goto("/me");
	const conversations = page.getByRole("navigation", { name: "Conversations" });

	await conversations.getByRole("link", { name: "New conversation" }).click();
	await expect(page).toHaveURL(/\/direct$/);
	await expect(page.getByRole("heading", { level: 1, name: "Direct conversations" })).toBeVisible();

	await page.goto("/teams");
	await expect(page.getByText("This level arrives in a later slice.")).toBeVisible();

	await conversations.getByRole("link", { name: /All channels/ }).click();
	await expect(page.getByRole("heading", { level: 1, name: "Channels" })).toBeVisible();

	await page.getByRole("link", { name: "Inbox" }).click();
	await expect(page.getByRole("heading", { level: 1, name: "Inbox" })).toBeVisible();
	await expect(page.getByText("Inbox zero: nothing needs you.")).toBeVisible();
});

test("unknown paths show a way back", async ({ page }) => {
	await page.goto("/nope");

	await expect(
		page.getByRole("heading", { level: 1, name: "There's nothing here." }),
	).toBeVisible();
	await page.getByRole("link", { name: "Go to My agent" }).click();
	await expect(page).toHaveURL(/\/me$/);
});

test("the old /agent path leads to Sessions", async ({ page }) => {
	await page.goto("/agent");
	await expect(page).toHaveURL(/\/sessions$/);
});
