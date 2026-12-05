// The example feature: View → Use case → Service → GetServerInfoCommand → bus + middleware → handler → adapter
// → generated API client, with the result in the store and back in the view.
import { expect, type Page, test } from "@playwright/test";
import { mockEventStream, mockServerInfo, mockSession, serverInfoExample } from "./hub-mocks";

test.beforeEach(async ({ page }) => {
	await mockSession(page);
	await mockEventStream(page);
});

const serverInfo = (page: Page) => page.getByRole("region", { name: "This hub" });

test("shows the hub's version and dev mode", async ({ page }) => {
	await mockServerInfo(page, serverInfoExample);

	await page.goto("/settings/about");

	await expect(serverInfo(page)).toContainText("Hub 0.1.0");
	await expect(serverInfo(page)).toContainText("API 0.1.0");
	await expect(serverInfo(page)).toContainText("dev mode");
});

test("refresh executes the command again", async ({ page }) => {
	await mockServerInfo(page, serverInfoExample, {
		...serverInfoExample,
		version: "0.2.0",
		dev: false,
	});
	await page.goto("/settings/about");
	await expect(serverInfo(page)).toContainText("Hub 0.1.0");

	await serverInfo(page).getByRole("button", { name: "Refresh" }).click();

	await expect(serverInfo(page)).toContainText("Hub 0.2.0");
	await expect(serverInfo(page)).not.toContainText("dev mode");
});

test("a problem from the API becomes a notice with the server's hint", async ({ page }) => {
	await mockServerInfo(page, {
		problem: {
			type: "about:blank",
			title: "Service Unavailable",
			status: 503,
			code: "maintenance",
			hint: "Try again in a minute.",
		},
	});

	await page.goto("/settings/about");

	await expect(serverInfo(page)).toContainText("Couldn't load hub details.");
	const notice = page.getByRole("alert");
	await expect(notice).toContainText("Service Unavailable");
	await expect(notice).toContainText("Try again in a minute.");

	await notice.getByRole("button", { name: "Dismiss" }).click();
	await expect(page.getByRole("alert")).toHaveCount(0);
});

test("an unreachable hub gets a translated notice and recovers on refresh", async ({ page }) => {
	await mockServerInfo(page, "unreachable", serverInfoExample);

	await page.goto("/settings/about");

	await expect(page.getByRole("alert")).toContainText(
		"Can't reach the hub. Check that it's running and try again.",
	);
	await serverInfo(page).getByRole("button", { name: "Refresh" }).click();
	await expect(serverInfo(page)).toContainText("Hub 0.1.0");
});
