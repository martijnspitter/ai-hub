// The admin audit log in Settings → Hub (#326): who did what and when, filtered by kind, a page at a time. The hub
// decides who may read it; the app only keeps the section from members and says "admins only" at a direct URL.
import { expect, type Page, test } from "@playwright/test";
import {
	auditEvent,
	bob,
	bootstrapExample,
	mockAuditLog,
	mockEventStream,
	mockServerInfo,
	mockSession,
	serverInfoExample,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

const member = {
	...bootstrapExample,
	me: { ...bootstrapExample.me, user: { ...bootstrapExample.me.user, role: "member" as const } },
};

const log = [
	auditEvent(5, "token.issued", { token_kind: "agent", user_id: "usr_bob" }),
	auditEvent(4, "user.role_changed", { user_id: "usr_bob", role: "admin" }),
	auditEvent(3, "wake.grant_revoked", { grant_id: "wgr_1" }, bob),
	auditEvent(2, "user.role_changed", { user_id: "usr_cleo", role: "member" }),
	auditEvent(1, "runner.registered", { runner_id: "run_1" }),
];

const settingsNav = (page: Page) => page.getByRole("navigation", { name: "Settings" });
const entries = (page: Page) => page.getByTestId("audit-entry");

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page, serverInfoExample);
	await mockEventStream(page);
});

test("an admin reads the log: who, what, when and details; unknown kinds show as the hub names them", async ({
	page,
}) => {
	await mockSession(page);
	await mockAuditLog(page, log);

	await page.goto("/settings/about");
	await settingsNav(page).getByRole("link", { name: "Audit log" }).click();

	await expect(page).toHaveURL(/\/settings\/audit$/);
	await expect(page.getByRole("heading", { level: 1, name: "Audit log" })).toBeVisible();
	await expect(entries(page)).toHaveCount(2);
	const first = entries(page).first();
	await expect(first).toContainText("token.issued");
	await expect(first).toContainText("Anna");
	await expect(first).toContainText("@anna");
	await expect(first).toContainText("Dec 1, 2026, 10:05 UTC");
	await expect(first).toContainText("token_kind");
	await expect(entries(page).nth(1)).toContainText("Role changed");
	await expect(entries(page).nth(1)).toContainText("usr_bob");
	await page.screenshot({ path: screenshotPath("326-audit-log.png"), fullPage: true });
});

test("Load more pages the log until there is no more", async ({ page }) => {
	await mockSession(page);
	const requests = await mockAuditLog(page, log);

	await page.goto("/settings/audit");
	await expect(entries(page)).toHaveCount(2);
	await page.getByRole("button", { name: "Load more" }).click();
	await expect(entries(page)).toHaveCount(4);
	await page.getByRole("button", { name: "Load more" }).click();
	await expect(entries(page)).toHaveCount(5);
	await expect(page.getByRole("button", { name: "Load more" })).toHaveCount(0);
	expect(requests.at(-1)?.searchParams.get("after")).toBe("evt_audit2");
});

test("the filter asks the hub for one kind, and back to all", async ({ page }) => {
	await mockSession(page);
	const requests = await mockAuditLog(page, log);

	await page.goto("/settings/audit");
	await expect(entries(page)).toHaveCount(2);
	await page.getByRole("combobox", { name: "Kind of entry" }).click();
	await page.getByRole("option", { name: "Role changed" }).click();

	await expect(entries(page)).toHaveCount(2);
	await expect(entries(page).first()).toHaveAttribute("data-kind", "user.role_changed");
	await expect(entries(page).nth(1)).toHaveAttribute("data-kind", "user.role_changed");
	expect(requests.at(-1)?.searchParams.get("type")).toBe("user.role_changed");
	await expect(page.getByRole("button", { name: "Load more" })).toHaveCount(0);

	await page.getByRole("combobox", { name: "Kind of entry" }).click();
	await page.getByRole("option", { name: "All kinds" }).click();
	await expect(entries(page).first()).toHaveAttribute("data-kind", "token.issued");
	expect(requests.at(-1)?.searchParams.has("type")).toBe(false);
});

test("an empty log and a failed read say so, and a failed read can be retried", async ({
	page,
}) => {
	await mockSession(page);
	await mockAuditLog(page, [], { status: 500 });
	await page.goto("/settings/audit");
	await expect(page.getByText("Couldn't load the audit log.")).toBeVisible();

	await page.unroute((url) => url.pathname === "/v1/admin/audit");
	await mockAuditLog(page, []);
	await page.getByRole("button", { name: "Try again" }).click();
	await expect(page.getByText("Nothing to show: no audited change matches.")).toBeVisible();
});

test("a member has no Audit log in Settings, and the direct URL says admins only", async ({
	page,
}) => {
	await mockSession(page, member);
	const requests = await mockAuditLog(page, log, { status: 403 });

	await page.goto("/settings/profile");
	await expect(settingsNav(page).getByRole("link", { name: "Profile" })).toBeVisible();
	await expect(settingsNav(page).getByRole("link", { name: "Audit log" })).toHaveCount(0);

	await page.goto("/settings/audit");
	await expect(page.getByRole("heading", { level: 1, name: "Audit log" })).toBeVisible();
	await expect(page.getByText("Only admins of this hub can see this.")).toBeVisible();
	await expect(page.getByTestId("audit-log")).toHaveCount(0);
	expect(requests).toHaveLength(0);
});

for (const theme of ["light", "dark", "high-contrast"] as const) {
	test(`screenshot of the audit log (${theme})`, async ({ page }) => {
		await page.addInitScript((value) => localStorage.setItem("ai-hub:theme", value), theme);
		await mockSession(page);
		await mockAuditLog(page, log);
		await page.goto("/settings/audit");
		await expect(entries(page)).toHaveCount(2);
		await page.screenshot({ path: screenshotPath(`326-audit-log-${theme}.png`), fullPage: true });
	});
}
