// Settings → Hub → Members (#649): admins see everyone in the org, who is an admin and who is deactivated, and
// promote, demote, deactivate and reactivate people in the web. The hub is a stateful fake (`mockMembersAdmin`): like
// the real one the writes answer, and `user.*` events from the event stream change the list, so a change made with
// the CLI shows up without a reload.
import { expect, type Page, test } from "./fixtures";
import {
	anna,
	bob,
	bootstrapExample,
	hubEvent,
	mockLiveEventStream,
	mockMembersAdmin,
	mockServerInfo,
	mockSession,
	user,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";
import { animationsDone } from "./settle";

const member = {
	...bootstrapExample,
	me: { ...bootstrapExample.me, user: { ...bootstrapExample.me.user, role: "member" as const } },
};

const cleo = { type: "user", id: "usr_cleo", handle: "cleo", display_name: "Cleo" } as const;
const dan = { type: "user", id: "usr_dan", handle: "dan", display_name: "Dan" } as const;

const people = () => [
	{ ...user(anna), role: "admin" as const, email: "anna@acme.test" },
	user(bob),
	user(cleo),
	{ ...user(dan), deactivated_at: "2026-12-10T08:00:00Z" },
];

const roleChanged = (seq: number, id: string, role: "admin" | "member") =>
	hubEvent(seq, "user.role_changed", `user:${id}`, { user_id: id, role });
const deactivated = (seq: number, id: string) => ({
	...hubEvent(seq, "user.deactivated", `user:${id}`, { user_id: id }),
	occurred_at: "2026-12-11T09:00:00Z",
});
const reactivated = (seq: number, id: string) =>
	hubEvent(seq, "user.reactivated", `user:${id}`, { user_id: id });

async function openTab(page: Page, users = people(), role: "admin" | "member" = "admin") {
	await mockServerInfo(page);
	await mockSession(page, role === "admin" ? bootstrapExample : member);
	const stream = await mockLiveEventStream(page);
	const hub = await mockMembersAdmin(page, users);
	return { stream, hub };
}

async function openMembers(page: Page) {
	await page.goto("/settings/members");
	await expect(page.getByRole("heading", { level: 1, name: "Members" })).toBeVisible();
	await expect(page.getByTestId("member-row").first()).toBeVisible();
}

const rowOf = (page: Page, name: string) =>
	page.getByTestId("member-row").filter({ has: page.getByText(name, { exact: true }) });
const menuOf = (page: Page, name: string) =>
	rowOf(page, name).getByRole("button", { name: `Actions for ${name}` });
const names = (page: Page) =>
	page
		.getByTestId("member-row")
		.evaluateAll((rows) =>
			rows.map((row) => row.querySelector("span.font-medium")?.textContent ?? ""),
		);

test.describe("an admin", () => {
	test("sees everyone: admins first, You on their own row, the deactivated apart with the date", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page);
		await openMembers(page);

		expect(await names(page)).toEqual(["Anna", "Bob", "Cleo", "Dan"]);
		const anna = rowOf(page, "Anna");
		await expect(anna).toContainText("@anna");
		await expect(anna).toContainText("anna@acme.test");
		await expect(anna.getByText("Admin", { exact: true })).toBeVisible();
		await expect(anna.getByText("You", { exact: true })).toBeVisible();
		await expect(rowOf(page, "Bob").getByText("Admin", { exact: true })).toHaveCount(0);
		await expect(rowOf(page, "Bob").getByText("You", { exact: true })).toHaveCount(0);
		const section = page.getByRole("region", { name: "Deactivated" });
		await expect(section.getByTestId("member-row")).toHaveCount(1);
		await expect(section).toContainText("Dan");
		await expect(section).toContainText("Deactivated Dec 10, 2026");
	});

	test("reaches the page with g b, and sees it in the settings sidebar", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page);
		await page.goto("/settings/profile");
		await expect(page.getByRole("heading", { level: 1, name: "Profile" })).toBeVisible();
		await page.keyboard.press("g");
		await page.keyboard.press("b");
		await expect(page).toHaveURL(/\/settings\/members$/);
		await expect(page.getByRole("link", { name: "Members" })).toHaveAttribute(
			"aria-current",
			"page",
		);
	});

	test("makes a member an admin: one request, and the row changes with the event, not the response", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { stream, hub } = await openTab(page);
		await openMembers(page);

		await menuOf(page, "Bob").click();
		await expect(page.getByRole("menuitem")).toHaveText(["Make admin", "Deactivate…"]);
		await page.getByRole("menuitem", { name: "Make admin" }).click();
		await expect.poll(() => hub.calls).toEqual(["role:usr_bob:admin"]);
		await expect(rowOf(page, "Bob").getByText("Admin", { exact: true })).toHaveCount(0);

		stream.publish(roleChanged(1, "usr_bob", "admin"));
		await expect(rowOf(page, "Bob").getByText("Admin", { exact: true })).toBeVisible();
		expect(await names(page)).toEqual(["Anna", "Bob", "Cleo", "Dan"]);
		await menuOf(page, "Bob").click();
		await expect(page.getByRole("menuitem")).toHaveText(["Make member", "Deactivate…"]);
		await page.getByRole("menuitem", { name: "Make member" }).click();
		await expect.poll(() => hub.calls).toEqual(["role:usr_bob:admin", "role:usr_bob:member"]);
	});

	test("deactivates after a question with Cancel focused, then reactivates", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { stream, hub } = await openTab(page);
		await openMembers(page);

		await menuOf(page, "Cleo").click();
		await page.getByRole("menuitem", { name: "Deactivate…" }).click();
		const dialog = page.getByRole("dialog", { name: "Deactivate Cleo?" });
		await expect(dialog).toContainText("sign-ins in the terminal and the web");
		await expect(dialog).toContainText("their agent is deactivated too");
		await expect(dialog).toContainText("Their messages stay");
		await expect(dialog.getByRole("button", { name: "Cancel" })).toBeFocused();
		expect(hub.calls).toEqual([]);

		await dialog.getByRole("button", { name: "Cancel" }).click();
		await expect(dialog).toBeHidden();
		expect(hub.calls).toEqual([]);

		await menuOf(page, "Cleo").click();
		await page.getByRole("menuitem", { name: "Deactivate…" }).click();
		await page
			.getByRole("dialog", { name: "Deactivate Cleo?" })
			.getByRole("button", { name: "Deactivate" })
			.click();
		await expect.poll(() => hub.calls).toEqual(["deactivate:usr_cleo"]);
		await expect(page.getByRole("dialog")).toBeHidden();

		stream.publish(deactivated(1, "usr_cleo"));
		const section = page.getByRole("region", { name: "Deactivated" });
		await expect(section).toContainText("Cleo");
		await expect(section).toContainText("Deactivated Dec 11, 2026");
		await expect(
			page.getByRole("list", { name: "People" }).getByText("Cleo", { exact: true }),
		).toHaveCount(0);

		await menuOf(page, "Cleo").click();
		await expect(page.getByRole("menuitem")).toHaveText(["Reactivate"]);
		await page.getByRole("menuitem", { name: "Reactivate" }).click();
		await expect.poll(() => hub.calls).toEqual(["deactivate:usr_cleo", "reactivate:usr_cleo"]);
		stream.publish(reactivated(2, "usr_cleo"));
		await expect(
			page.getByRole("list", { name: "People" }).getByText("Cleo", { exact: true }),
		).toBeVisible();
	});

	test("is asked before making themselves a member, and loses the Hub settings when it happens", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { stream, hub } = await openTab(page, [
			{ ...user(anna), role: "admin" as const },
			{ ...user(cleo), role: "admin" as const },
			user(bob),
		]);
		await openMembers(page);

		await menuOf(page, "Anna").click();
		await page.getByRole("menuitem", { name: "Make member" }).click();
		const dialog = page.getByRole("dialog", { name: "Make yourself a member?" });
		await expect(dialog).toContainText("You will lose access to the Hub settings.");
		await expect(dialog.getByRole("button", { name: "Cancel" })).toBeFocused();
		expect(hub.calls).toEqual([]);
		await dialog.getByRole("button", { name: "Make member" }).click();
		await expect.poll(() => hub.calls).toEqual(["role:usr_anna:member"]);

		stream.publish(roleChanged(1, "usr_anna", "member"));
		await expect(page.getByText("Only admins of this hub can see this.")).toBeVisible();
		await expect(page.getByRole("link", { name: "Members" })).toHaveCount(0);
		await expect(page.getByTestId("members")).toHaveCount(0);
	});

	test("shows the hub's hint when the last admin can't be demoted", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { hub } = await openTab(page);
		await openMembers(page);

		// Greyed out as a prediction while Anna is the only admin; the hub still decides.
		await menuOf(page, "Anna").click();
		await expect(page.getByRole("menuitem", { name: "Make member" })).toBeDisabled();
		await expect(page.getByRole("menuitem", { name: "Deactivate…" })).toBeDisabled();
		await page.keyboard.press("Escape");

		hub.problem = {
			type: "about:blank",
			title: "The hub keeps one admin",
			status: 409,
			code: "last_admin",
			hint: "Make someone else an admin first.",
		};
		await menuOf(page, "Bob").click();
		await page.getByRole("menuitem", { name: "Make admin" }).click();
		const alert = page.getByRole("alert");
		await expect(alert).toContainText("The hub keeps one admin");
		await expect(alert).toContainText("Make someone else an admin first.");
	});

	test("changes made elsewhere show up live: a person joins, is promoted, deactivated", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { stream } = await openTab(page);
		await openMembers(page);

		stream.publish(
			hubEvent(1, "user.joined", "user:usr_eve", {
				user_id: "usr_eve",
				handle: "eve",
				email: "eve@acme.test",
				display_name: "Eve",
				role: "member",
				provider: "google",
				subject: "sub-eve",
			}),
		);
		await expect(rowOf(page, "Eve")).toBeVisible();
		stream.publish(roleChanged(2, "usr_eve", "admin"));
		await expect(rowOf(page, "Eve").getByText("Admin", { exact: true })).toBeVisible();
		stream.publish(deactivated(3, "usr_eve"));
		await expect(
			page.getByRole("region", { name: "Deactivated" }).getByText("Eve", { exact: true }),
		).toBeVisible();
	});

	test("works from the keyboard: j and k select a person, ⌘K offers what applies to them", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { hub } = await openTab(page);
		await openMembers(page);

		await page.keyboard.press("j");
		await expect(page.getByTestId("member-row").first()).toHaveAttribute("data-selected", "true");
		await page.keyboard.press("j");
		await expect(rowOf(page, "Bob")).toHaveAttribute("data-selected", "true");
		await page.keyboard.press("ControlOrMeta+k");
		const input = page.getByRole("combobox");
		await input.fill("this person");
		await expect(page.getByRole("option", { name: "Make this person an admin" })).toBeVisible();
		await expect(page.getByRole("option", { name: "Make this person a member" })).toHaveCount(0);
		await expect(page.getByRole("option", { name: "Reactivate this person" })).toHaveCount(0);
		await page.getByRole("option", { name: "Deactivate this person…" }).click();
		// Deactivating from ⌘K asks too.
		await expect(page.getByRole("dialog", { name: "Deactivate Bob?" })).toBeVisible();
		expect(hub.calls).toEqual([]);
	});

	test("is told when they are the only one so far, and where to go next", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page, [{ ...user(anna), role: "admin" as const }]);
		await openMembers(page);
		await expect(page.getByText("Only you so far")).toBeVisible();
		await page.getByRole("link", { name: "Get started" }).click();
		await expect(page).toHaveURL(/\/get-started$/);
	});

	test("sees a failure with Try again", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await mockServerInfo(page);
		await mockSession(page, bootstrapExample);
		await mockLiveEventStream(page);
		let fail = true;
		await page.route(
			(url) => url.pathname === "/v1/users",
			(route) =>
				fail
					? route.fulfill({
							status: 500,
							json: { type: "about:blank", title: "Boom", status: 500, code: "internal" },
						})
					: route.fulfill({ json: { data: people(), next_cursor: null } }),
		);
		await page.goto("/settings/members");
		await expect(page.getByText("Couldn't load the people of this hub.")).toBeVisible();
		fail = false;
		await page.getByRole("button", { name: "Try again" }).click();
		await expect(rowOf(page, "Bob")).toBeVisible();
	});
});

test.describe("a member", () => {
	test("doesn't see the section and is told it is for admins, with a way to their profile", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page, people(), "member");
		await page.goto("/settings/profile");
		await expect(page.getByRole("heading", { level: 1, name: "Profile" })).toBeVisible();
		await expect(page.getByRole("link", { name: "Members" })).toHaveCount(0);
		await page.goto("/settings/members");
		await expect(page.getByText("Only admins of this hub can see this.")).toBeVisible();
		await expect(page.getByTestId("members")).toHaveCount(0);
		await page.getByRole("link", { name: "Go to your profile settings" }).click();
		await expect(page).toHaveURL(/\/settings\/profile$/);
	});
});

test.describe("on a phone", () => {
	test("rows stack, the menu is a sheet with 44px items", async ({ page }) => {
		await page.setViewportSize({ width: 390, height: 844 });
		const { hub } = await openTab(page);
		await openMembers(page);

		const trigger = menuOf(page, "Bob");
		const box = await trigger.boundingBox();
		expect(box?.width).toBeGreaterThanOrEqual(44);
		expect(box?.height).toBeGreaterThanOrEqual(44);
		await trigger.click();
		const sheet = page.getByRole("dialog", { name: "Actions for Bob" });
		await expect(sheet).toBeVisible();
		await animationsDone(page);
		const item = sheet.getByRole("button", { name: "Make admin" });
		expect((await item.boundingBox())?.height).toBeGreaterThanOrEqual(44);
		await item.click();
		await expect(sheet).toBeHidden();
		await expect.poll(() => hub.calls).toEqual(["role:usr_bob:admin"]);
	});

	test("the menu's sheet fits its two items, rests on the bottom and drags closed (#673)", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 390, height: 844 });
		await openTab(page);
		await openMembers(page);

		await menuOf(page, "Bob").click();
		const sheet = page.getByRole("dialog", { name: "Actions for Bob" });
		await expect(sheet).toBeVisible();
		await animationsDone(page);
		const box = await sheet.boundingBox();
		if (!box) {
			throw new Error("no sheet");
		}
		expect(box.width).toBe(390);
		expect(box.height).toBeLessThan(844 * 0.4);
		expect(Math.round(box.y + box.height)).toBe(844);
		await expect(sheet.getByRole("button", { name: "Deactivate…" })).toBeInViewport();

		// The grabber is drawn (#673 found it had no colour) and still closes a short sheet.
		const grabber = sheet.locator("[data-grabber]");
		const bar = await grabber
			.locator("span")
			.evaluate((element) => getComputedStyle(element).backgroundColor);
		expect(bar).not.toBe("rgba(0, 0, 0, 0)");
		const at = await grabber.boundingBox();
		if (!at) {
			throw new Error("no grabber");
		}
		await page.mouse.move(at.x + at.width / 2, at.y + at.height / 2);
		await page.mouse.down();
		await page.mouse.move(at.x + at.width / 2, at.y + at.height / 2 + 120, { steps: 6 });
		await page.mouse.up();
		await expect(sheet).toHaveCount(0);
	});
});

test.describe("screenshots", () => {
	for (const theme of ["light", "dark", "high-contrast"] as const) {
		test(`the row menu's sheet reads at 390 px in ${theme} (#673)`, async ({ page }) => {
			await page.setViewportSize({ width: 390, height: 844 });
			await openTab(page);
			await openMembers(page);
			await page.evaluate((value) => {
				document.documentElement.dataset.theme = value;
			}, theme);
			await menuOf(page, "Bob").click();
			await expect(page.getByRole("dialog", { name: "Actions for Bob" })).toBeVisible();
			await animationsDone(page);
			await page.screenshot({ path: screenshotPath(`673-members-sheet-390-${theme}.png`) });
		});

		test(`the page and the question read in ${theme}`, async ({ page }) => {
			await page.setViewportSize({ width: 1440, height: 900 });
			await openTab(page);
			await openMembers(page);
			await page.evaluate((value) => {
				document.documentElement.dataset.theme = value;
			}, theme);
			await page.screenshot({ path: screenshotPath(`649-members-${theme}.png`) });
			await menuOf(page, "Bob").click();
			await animationsDone(page);
			await page.screenshot({ path: screenshotPath(`649-members-menu-${theme}.png`) });
			await page.getByRole("menuitem", { name: "Deactivate…" }).click();
			await expect(page.getByRole("dialog", { name: "Deactivate Bob?" })).toBeVisible();
			await animationsDone(page);
			await page.screenshot({ path: screenshotPath(`649-members-question-${theme}.png`) });
		});
	}

	test("the page and the sheet read at 390 px", async ({ page }) => {
		await page.setViewportSize({ width: 390, height: 844 });
		await openTab(page);
		await openMembers(page);
		await page.screenshot({ path: screenshotPath("649-members-390.png"), fullPage: true });
		await menuOf(page, "Bob").click();
		await expect(page.getByRole("dialog", { name: "Actions for Bob" })).toBeVisible();
		await animationsDone(page);
		await page.screenshot({ path: screenshotPath("649-members-sheet-390.png") });
	});
});
