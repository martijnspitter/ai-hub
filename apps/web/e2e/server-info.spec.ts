// The example feature: View → Use case → Service → GetServerInfoCommand → bus + middleware → handler → adapter
// → generated API client, with the result in the store and back in the view.
import { expect, type Page, test } from "./fixtures";
import { mockEventStream, mockServerInfo, mockSession, serverInfoExample } from "./hub-mocks";

test.beforeEach(async ({ page }) => {
	await mockSession(page);
	await mockEventStream(page);
});

const serverInfo = (page: Page) => page.getByRole("region", { name: "This hub" });

test("shows the hub's version, and dev mode", async ({ page }) => {
	await mockServerInfo(page, serverInfoExample);

	await page.goto("/settings/about");

	await expect(serverInfo(page)).toContainText("Hub 0.1.0 · dev build");
	await expect(serverInfo(page)).toContainText("API 0.1.0");
	await expect(serverInfo(page)).toContainText("dev mode");
});

test("a release says so, with the command that adds another machine", async ({ page }) => {
	await mockServerInfo(page, {
		...serverInfoExample,
		dev: false,
		build: "release",
		install_command: "curl -fsSL https://hub.acme.test/install | sh",
	});

	await page.goto("/settings/about");

	await expect(serverInfo(page)).toContainText("Hub 0.1.0 · release");
	await expect(serverInfo(page)).toContainText("To add another machine, run this on it:");
	await expect(serverInfo(page)).toContainText("curl -fsSL https://hub.acme.test/install | sh");
	await expect(serverInfo(page)).not.toContainText("dev build");
	await expect(serverInfo(page)).not.toContainText("dev mode");
});

test("a release without a public URL has no command to show", async ({ page }) => {
	await mockServerInfo(page, { ...serverInfoExample, dev: false, build: "release" });

	await page.goto("/settings/about");

	await expect(serverInfo(page)).toContainText("Hub 0.1.0 · release");
	await expect(serverInfo(page)).not.toContainText("To add another machine");
	await expect(serverInfo(page)).not.toContainText("no installer");
});

test("a dev build says it has no installer, apart from dev mode", async ({ page }) => {
	await mockServerInfo(page, { ...serverInfoExample, dev: false, build: "dev" });

	await page.goto("/settings/about");

	await expect(serverInfo(page)).toContainText("Hub 0.1.0 · dev build");
	await expect(serverInfo(page)).toContainText(
		"A dev build has no installer: people build hub from source.",
	);
	await expect(serverInfo(page)).not.toContainText("To add another machine");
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

	await expect(serverInfo(page)).toContainText("Couldn't load the hub's info.");
	const notice = page.getByRole("alert");
	await expect(notice).toContainText("Service Unavailable");
	await expect(notice).toContainText("Try again in a minute.");

	await notice.getByRole("button", { name: "Dismiss" }).click();
	await expect(page.getByRole("alert")).toHaveCount(0);
});

test("an unreachable hub gets a translated notice", async ({ page }) => {
	await mockServerInfo(page, "unreachable");

	await page.goto("/settings/about");

	await expect(page.getByRole("alert")).toContainText(
		"Can't reach the hub. Check that it's running and try again.",
	);
});

test("there is no Refresh button: the version keeps itself current", async ({ page }) => {
	await mockServerInfo(page, serverInfoExample);

	await page.goto("/settings/about");

	await expect(serverInfo(page)).toContainText("Hub 0.1.0");
	await expect(page.getByRole("button", { name: "Refresh" })).toHaveCount(0);
});

test("the dev badge is in the main sidebar in dev mode only", async ({ page }) => {
	await mockServerInfo(page, serverInfoExample);
	await page.goto("/");
	await expect(page.getByRole("complementary").getByText("dev mode")).toBeVisible();
});

test("no dev badge in the main sidebar in production", async ({ page }) => {
	await mockServerInfo(page, { ...serverInfoExample, dev: false });
	await page.goto("/");
	await expect(page.getByRole("complementary").getByText("Inbox").first()).toBeVisible();
	await expect(page.getByText("dev mode")).toHaveCount(0);
});
