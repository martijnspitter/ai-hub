// Settings → Hub → Org (ADR-0035 slice S2c, #372): an admin names the Org and edits who may join, in the web. The hub is a
// stateful fake (`mockOrgAdmin`); `org.named` and `org.allow_list_changed` from the event stream change the page, so a
// change made with the CLI shows up without a reload, and the Org's name shows on the login page and in the sidebar.
import { expect, type Page, test } from "./fixtures";
import {
	bootstrapExample,
	hubEvent,
	mockLiveEventStream,
	mockOrgAdmin,
	mockServerInfo,
	mockSession,
	mockUsers,
	orgSettings,
} from "./hub-mocks";

const member = {
	...bootstrapExample,
	me: { ...bootstrapExample.me, user: { ...bootstrapExample.me.user, role: "member" as const } },
};

type OrgSettings = Parameters<typeof orgSettings>[0];

async function openTab(page: Page, settings: OrgSettings = {}, role: "admin" | "member" = "admin") {
	await mockServerInfo(page);
	await mockSession(page, role === "admin" ? bootstrapExample : member);
	await mockUsers(page, [bootstrapExample.me.user]);
	const stream = await mockLiveEventStream(page);
	const hub = await mockOrgAdmin(page, orgSettings(settings));
	return { stream, hub };
}

async function openOrg(page: Page) {
	await page.goto("/settings/org");
	await expect(page.getByRole("heading", { level: 1, name: "Org" })).toBeVisible();
	await expect(page.getByRole("textbox", { name: "Name" })).toBeVisible();
}

const list = (page: Page, name: "Allowed email domains" | "Allowed email addresses") =>
	page.getByRole("region", { name });
const save = (page: Page) => page.getByRole("button", { name: "Save" });
const ran = (page: Page) =>
	page.evaluate(() => (window as unknown as { __hubCommands: string[] }).__hubCommands);

const problem = (code: string, status: number, hint: string) => ({
	type: "about:blank",
	title: `Hub says ${code}`,
	status,
	code,
	hint,
});

test.describe("an admin", () => {
	test("sees the name, the two lists and where each comes from", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page);
		await openOrg(page);

		await expect(page.getByRole("textbox", { name: "Name" })).toHaveValue("Acme");
		const domains = list(page, "Allowed email domains");
		await expect(domains.getByRole("listitem")).toHaveText(["acme.test"]);
		await expect(domains).toContainText("Set here");
		const emails = list(page, "Allowed email addresses");
		await expect(emails.getByRole("listitem")).toHaveText(["carol@partner.test"]);
		await expect(page.getByText("no longer match")).toHaveCount(0);
		await expect(save(page)).toBeDisabled();
	});

	test("reaches the page with g j, from the settings sidebar", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page);
		await page.goto("/settings/profile");
		await expect(page.getByRole("heading", { level: 1, name: "Profile" })).toBeVisible();
		await page.keyboard.press("g");
		await page.keyboard.press("j");
		await expect(page).toHaveURL(/\/settings\/org$/);
		await expect(page.getByRole("link", { name: "Org", exact: true })).toHaveAttribute(
			"aria-current",
			"page",
		);
	});

	test("edits the name and the lists, saves them with the version, and the page follows the events", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { stream, hub } = await openTab(page);
		await openOrg(page);

		await page.getByRole("textbox", { name: "Name" }).fill("Acme Inc");
		const domains = list(page, "Allowed email domains");
		await domains
			.getByRole("textbox", { name: "Add an allowed email domain" })
			.fill("@Partner.test");
		await domains.getByRole("button", { name: "Add domain" }).click();
		await expect(domains.getByRole("listitem")).toHaveText(["acme.test", "partner.test"]);
		await domains.getByRole("button", { name: "Remove the domain acme.test" }).click();
		const emails = list(page, "Allowed email addresses");
		// Enter adds the chip and doesn't submit the form.
		await emails
			.getByRole("textbox", { name: "Add an allowed email address" })
			.fill("dan@partner.test");
		await page.keyboard.press("Enter");
		await expect(emails.getByRole("listitem")).toHaveText([
			"carol@partner.test",
			"dan@partner.test",
		]);
		expect(hub.saved).toEqual([]);

		await expect(save(page)).toBeEnabled();
		await save(page).click();
		await expect
			.poll(() => hub.saved)
			.toEqual([
				{
					body: {
						name: "Acme Inc",
						domains: ["partner.test"],
						emails: ["carol@partner.test", "dan@partner.test"],
					},
					ifMatch: '"2"',
					key: expect.any(String),
				},
			]);
		// Nothing is predicted: the page keeps what was typed until the events say the same.
		stream.publish(
			hubEvent(1, "org.named", "org", { name: "Acme Inc" }),
			hubEvent(2, "org.allow_list_changed", "org", {
				domains: ["partner.test"],
				emails: ["carol@partner.test", "dan@partner.test"],
				before_domains: ["acme.test"],
				before_emails: ["carol@partner.test"],
			}),
		);
		await expect(save(page)).toBeDisabled();
		await expect(page.getByRole("textbox", { name: "Name" })).toHaveValue("Acme Inc");
		await expect(domains.getByRole("listitem")).toHaveText(["partner.test"]);
		// The count of people the new list no longer admits comes from the hub, read again after the event.
		await expect.poll(() => hub.reads).toBeGreaterThan(1);
		expect(await ran(page)).toContain("set_org");
	});

	test("adds what is typed into a field when saving, without pressing Add", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { hub } = await openTab(page);
		await openOrg(page);

		await list(page, "Allowed email domains")
			.getByRole("textbox", { name: "Add an allowed email domain" })
			.fill("new.test");
		await expect(save(page)).toBeEnabled();
		await save(page).click();

		await expect
			.poll(() => hub.saved.map((s) => s.body))
			.toEqual([{ domains: ["acme.test", "new.test"] }]);
		await expect(list(page, "Allowed email domains").getByRole("listitem")).toHaveText([
			"acme.test",
			"new.test",
		]);
	});

	test("refuses a value that isn't a domain or an address, at the field", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page);
		await openOrg(page);

		const domains = list(page, "Allowed email domains");
		await domains.getByRole("textbox", { name: "Add an allowed email domain" }).fill("nodot");
		await expect(domains).toContainText("Use a domain such as acme.test, without the @.");
		await expect(domains.getByRole("button", { name: "Add domain" })).toBeDisabled();
		await expect(save(page)).toBeDisabled();
		await page.getByRole("textbox", { name: "Name" }).fill("");
		await expect(page.getByText("A name needs at least one character.")).toBeVisible();
	});

	test("shows the people who no longer match, with the link to the members", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page, { unmatched_people: 2 });
		await openOrg(page);

		await expect(page.getByText("2 active people no longer match the list.")).toBeVisible();
		await page.getByRole("link", { name: "Open the members" }).click();
		await expect(page).toHaveURL(/\/settings\/members$/);
	});

	test("reads the list that the server's environment sets as read-only, and still edits the name", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { hub } = await openTab(page, { allow_list_source: "env" });
		await openOrg(page);

		const domains = list(page, "Allowed email domains");
		await expect(domains).toContainText("Set by the server's environment");
		await expect(domains.getByRole("listitem")).toHaveText(["acme.test"]);
		await expect(domains.getByRole("button")).toHaveCount(0);
		await expect(domains.getByRole("textbox")).toHaveCount(0);
		await expect(domains).toContainText("HUB_ALLOWED_DOMAINS");
		await expect(list(page, "Allowed email addresses").getByRole("textbox")).toHaveCount(0);

		await page.getByRole("textbox", { name: "Name" }).fill("Acme Inc");
		await save(page).click();
		await expect.poll(() => hub.saved.map((s) => s.body)).toEqual([{ name: "Acme Inc" }]);
	});

	for (const [code, status, hint, said] of [
		[
			"allow_list_empty",
			422,
			"Keep at least one domain or email.",
			"The list can't be empty: anyone with a Google account could join.",
		],
		[
			"allow_list_locks_you_out",
			422,
			"Add your own email address (or its domain) first.",
			"This list would no longer admit your own email, so you couldn't sign in again.",
		],
		[
			"org_setting_env_locked",
			409,
			"Change HUB_ALLOWED_DOMAINS and restart the hub.",
			"The server's environment sets the allow-list, so it can't be changed here.",
		],
	] as const) {
		test(`says why the hub refused with ${code}, with its hint, and keeps what was typed`, async ({
			page,
		}) => {
			await page.setViewportSize({ width: 1440, height: 900 });
			const { hub } = await openTab(page);
			await openOrg(page);
			hub.problem = problem(code, status, hint);

			const domains = list(page, "Allowed email domains");
			await domains.getByRole("button", { name: "Remove the domain acme.test" }).click();
			await save(page).click();

			const alert = page.getByRole("alert");
			await expect(alert).toContainText(said);
			await expect(alert).toContainText(hint);
			// The failure is in the form, once: no notice repeats it.
			await expect(page.getByText(said)).toHaveCount(1);
			await expect(domains.getByRole("listitem")).toHaveCount(0);
			// Typing again answers it.
			await domains.getByRole("textbox", { name: "Add an allowed email domain" }).fill("x.test");
			await expect(alert).toBeHidden();
		});
	}

	test("reads the settings again when they changed since, and says so", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { hub } = await openTab(page);
		await openOrg(page);
		hub.problem = problem(
			"org_version_mismatch",
			412,
			"Read them again (GET /v1/admin/org) and send the current version as If-Match.",
		);
		hub.settings = orgSettings({ version: 3, domains: ["acme.test", "other.test"] });

		await page.getByRole("textbox", { name: "Name" }).fill("Acme Inc");
		await save(page).click();

		await expect(page.getByRole("alert")).toContainText("changed somewhere else");
		await expect(page.getByRole("alert")).not.toContainText("GET /v1/admin/org");
		await expect(list(page, "Allowed email domains").getByRole("listitem")).toHaveText([
			"acme.test",
			"other.test",
		]);
		await expect(page.getByRole("textbox", { name: "Name" })).toHaveValue("Acme Inc");
	});

	test("changes with the events of someone else, without a reload", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { stream, hub } = await openTab(page);
		await openOrg(page);

		hub.settings = orgSettings({
			name: "Globex",
			unmatched_people: 1,
			domains: ["globex.test"],
			version: 4,
		});
		stream.publish(
			hubEvent(1, "org.named", "org", { name: "Globex" }),
			hubEvent(2, "org.allow_list_changed", "org", {
				domains: ["globex.test"],
				emails: ["carol@partner.test"],
				before_domains: ["acme.test"],
				before_emails: ["carol@partner.test"],
			}),
		);

		await expect(page.getByRole("textbox", { name: "Name" })).toHaveValue("Globex");
		await expect(list(page, "Allowed email domains").getByRole("listitem")).toHaveText([
			"globex.test",
		]);
		await expect(page.getByText("1 active person no longer matches the list.")).toBeVisible();
	});

	test("shows a failed read with a retry", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page);
		let failing = true;
		await page.route(
			(url) => url.pathname === "/v1/admin/org",
			(route) =>
				failing
					? route.fulfill({
							status: 500,
							contentType: "application/problem+json",
							json: problem("internal", 500, "Try again."),
						})
					: route.fallback(),
		);
		await page.goto("/settings/org");
		await expect(page.getByText("Couldn't read the organisation's settings.")).toBeVisible();
		failing = false;
		await page.getByRole("button", { name: "Try again" }).click();
		await expect(page.getByRole("textbox", { name: "Name" })).toHaveValue("Acme");
	});
});

test.describe("the Org's name", () => {
	test("is on the sign-in page", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await mockSession(page, "signedOut");
		await mockOrgAdmin(page, orgSettings({ name: "Acme" }));
		await page.goto("/");

		const card = page.getByRole("region", { name: "Sign in" });
		await expect(card.locator('[data-logo="wordmark"]')).toHaveText("Acme");
	});

	test("heads the sidebar and the Hub group of Settings, and follows org.named", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { stream } = await openTab(page, { name: "Acme" });
		await page.goto("/inbox");
		await expect(page.locator('[data-logo="wordmark"]').first()).toHaveText("Acme");

		await page.goto("/settings/profile");
		await expect(page.getByRole("heading", { level: 2, name: "Acme" })).toBeVisible();
		stream.publish(hubEvent(1, "org.named", "org", { name: "Globex" }));
		await expect(page.getByRole("heading", { level: 2, name: "Globex" })).toBeVisible();
	});

	test("falls back to the current wording when the Org has no name", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page, { name: "", name_source: "default" });
		await page.goto("/inbox");
		await expect(page.locator('[data-logo="wordmark"]').first()).toHaveText("AI Hub");
		await page.goto("/settings/profile");
		await expect(page.getByRole("heading", { level: 2, name: "Hub" })).toBeVisible();
	});
});

test.describe("a member", () => {
	test("doesn't see the section and is told it is for admins", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { hub } = await openTab(page, {}, "member");
		await page.goto("/settings/profile");
		await expect(page.getByRole("heading", { level: 1, name: "Profile" })).toBeVisible();
		await expect(page.getByRole("link", { name: "Org", exact: true })).toHaveCount(0);
		await page.goto("/settings/org");
		await expect(page.getByText("Only admins of this hub can see this.")).toBeVisible();
		await expect(page.getByRole("textbox", { name: "Name" })).toHaveCount(0);
		expect(hub.reads).toBe(0);
	});

	test("still sees the Org's name", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page, { name: "Acme" }, "member");
		await page.goto("/inbox");
		await expect(page.locator('[data-logo="wordmark"]').first()).toHaveText("Acme");
	});
});
