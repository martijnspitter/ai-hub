// The browser session (#26): dev login sets the session cookie (the hub's job), then bootstrap opens the app.
import { expect, test } from "@playwright/test";
import {
	bootstrapExample,
	devLoginProvider,
	googleLoginProvider,
	mockDevLogin,
	mockEventStream,
	mockLoginProviders,
	mockServerInfo,
	mockSession,
	mockSignOut,
} from "./hub-mocks";

test.beforeEach(async ({ page }) => {
	await mockServerInfo(page);
	await mockEventStream(page);
});

const loginForm = (page: import("@playwright/test").Page) =>
	page.getByRole("region", { name: "Sign in" });

test("without a session the app asks to sign in, and dev login opens it", async ({ page }) => {
	await mockSession(page, "signedOut", bootstrapExample);
	const logins = await mockDevLogin(page, {
		expires_at: "2027-03-01T10:00:00Z",
		me: bootstrapExample.me,
	});
	const streamRequest = page.waitForRequest("**/v1/events*");

	await page.goto("/channels");
	await expect(loginForm(page)).toContainText("sign in with any email, no password needed");
	await loginForm(page).getByLabel("Email").fill("anna@acme.test");
	await loginForm(page).getByLabel("Display name").fill("Anna");
	await loginForm(page).getByRole("button", { name: "Sign in" }).click();

	await expect(page.getByRole("heading", { level: 1, name: "Channels" })).toBeVisible();
	await expect(page).toHaveURL(/\/channels$/);
	const account = page.getByRole("region", { name: "Account" });
	await expect(account).toContainText("Anna");
	await expect(account).toContainText("@anna");
	expect(logins).toHaveLength(1);
	expect(logins[0]?.postDataJSON()).toEqual({ email: "anna@acme.test", display_name: "Anna" });
	expect(await logins[0]?.headerValue("Hub-CSRF")).toBe("1");
	// The stream starts from bootstrap's seq once signed in.
	expect(new URL((await streamRequest).url()).searchParams.get("after")).toBe("0");
});

test("a refused dev login shows the hub's problem and keeps the form", async ({ page }) => {
	await mockSession(page, "signedOut");
	await mockDevLogin(page, {
		problem: {
			type: "about:blank",
			title: "Not Found",
			status: 404,
			code: "dev_login_disabled",
			hint: "Sign in with a configured login provider (GET /v1/auth/providers).",
		},
	});

	await page.goto("/");
	await loginForm(page).getByLabel("Email").fill("anna@acme.test");
	await loginForm(page).getByRole("button", { name: "Sign in" }).click();

	await expect(page.getByRole("alert")).toContainText(
		"Dev login is off: this hub doesn't run in dev mode.",
	);
	await expect(loginForm(page).getByRole("button", { name: "Sign in" })).toBeEnabled();
});

test("a hub with Google offers it: the link starts the hub's Google sign-in", async ({ page }) => {
	await mockSession(page, "signedOut");
	await mockLoginProviders(page, [googleLoginProvider]);

	await page.goto("/");

	const google = loginForm(page).getByRole("link", { name: "Sign in with Google" });
	await expect(google).toHaveAttribute("href", "/v1/auth/google/start");
	// Outside dev mode there is no dev login.
	await expect(loginForm(page).getByLabel("Email")).toHaveCount(0);
});

test("in dev mode with Google, both ways to sign in are offered", async ({ page }) => {
	await mockSession(page, "signedOut");
	await mockLoginProviders(page, [devLoginProvider, googleLoginProvider]);

	await page.goto("/");

	await expect(loginForm(page).getByRole("link", { name: "Sign in with Google" })).toBeVisible();
	await expect(loginForm(page).getByLabel("Email")).toBeVisible();
});

test("a refused Google sign-in comes back with the reason, once", async ({ page }) => {
	await mockSession(page, "signedOut");
	await mockLoginProviders(page, [googleLoginProvider]);

	await page.goto("/?login_error=sign_in_not_allowed");

	await expect(page.getByRole("alert")).toContainText("This account may not sign in to this hub.");
	// The reason leaves the address bar, so a reload doesn't show it again.
	await expect(page).toHaveURL(/\/$/);
});

test("signing out ends the session and returns to the login screen", async ({ page }) => {
	await mockSession(page);
	const signOuts = await mockSignOut(page);

	await page.goto("/me");
	await page.getByRole("button", { name: "Account menu" }).click();
	await page.getByRole("menuitem", { name: "Sign out" }).click();

	await expect(loginForm(page)).toBeVisible();
	expect(signOuts).toHaveLength(1);
	expect(await signOuts[0]?.headerValue("Hub-CSRF")).toBe("1");
});
