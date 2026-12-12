// Settings → Hub → Connections (#650): admins connect the org to GitHub and Linear, see the connections and revoke
// them, in the web. The hub is a stateful fake (`mockConnectionsAdmin`); `connection.created` and `connection.revoked`
// from the event stream change the cards, so a connection made with the CLI shows up without a reload. Every secret
// here is a fake that doesn't look like a credential (no PEM header).
import { expect, type Page, test } from "./fixtures";
import {
	bob,
	bootstrapExample,
	githubConnection,
	hubEvent,
	linearConnection,
	mockConnectionsAdmin,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockUsers,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";
import { animationsDone } from "./settle";

const member = {
	...bootstrapExample,
	me: { ...bootstrapExample.me, user: { ...bootstrapExample.me.user, role: "member" as const } },
};

const keyBody = "example-private-key-body-line-1\nexample-private-key-body-line-2\n";
const secret = "example-webhook-secret-0123456789";
const apiKey = "example-api-key-0123456789";

const createdEvent = (seq: number, id: string, kind: "github" | "linear") =>
	hubEvent(
		seq,
		"connection.created",
		`connection:${id}`,
		kind === "github"
			? { connection_id: id, kind, app_id: 123456, installation_id: 7890123 }
			: {
					connection_id: id,
					kind,
					app_id: 0,
					installation_id: 0,
					workspace: "acme",
					teams: ["ENG", "OPS"],
				},
	);
const revokedEvent = (seq: number, id: string, kind: string) => ({
	...hubEvent(seq, "connection.revoked", `connection:${id}`, { connection_id: id, kind }),
	occurred_at: "2026-12-11T09:00:00Z",
});

async function openTab(
	page: Page,
	connections: Parameters<typeof mockConnectionsAdmin>[1] = [],
	role: "admin" | "member" = "admin",
) {
	await mockServerInfo(page);
	await mockSession(page, role === "admin" ? bootstrapExample : member);
	await mockUsers(page, [
		bootstrapExample.me.user,
		{
			...bootstrapExample.me.user,
			id: bob.id,
			handle: bob.handle,
			display_name: bob.display_name,
			email: "bob@acme.test",
			role: "member",
		},
	]);
	const stream = await mockLiveEventStream(page);
	const hub = await mockConnectionsAdmin(page, connections);
	return { stream, hub };
}

const cardOf = (page: Page, service: "GitHub" | "Linear") =>
	page.getByRole("region", { name: service });
const dialogOf = (page: Page, title: string) => page.getByRole("dialog", { name: title });
const ran = (page: Page) =>
	page.evaluate(() => (window as unknown as { __hubCommands: string[] }).__hubCommands);

async function openConnections(page: Page) {
	await page.goto("/settings/connections");
	await expect(page.getByRole("heading", { level: 1, name: "Connections" })).toBeVisible();
	await expect(cardOf(page, "GitHub")).toBeVisible();
}

/** Fills the GitHub dialog with fake values (the key is picked from a file, like an admin would). */
async function fillGitHub(page: Page) {
	const dialog = dialogOf(page, "Connect GitHub");
	await dialog.getByLabel("App id").fill("123456");
	await dialog.getByLabel("Installation id").fill("7890123");
	await dialog
		.locator('input[type="file"]')
		.setInputFiles({ name: "acme-hub.pem", mimeType: "text/plain", buffer: Buffer.from(keyBody) });
	await expect(dialog.getByText("Private key ready (2 lines)")).toBeVisible();
	await dialog.getByLabel("Webhook secret", { exact: true }).fill(secret);
	return dialog;
}

test.describe("an admin", () => {
	test("sees one card per service, not connected, saying what the connection gives", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page);
		await openConnections(page);

		const github = cardOf(page, "GitHub");
		await expect(github).toContainText("Not connected");
		await expect(github).toContainText("live state");
		await expect(github.getByRole("button", { name: "Connect GitHub…" })).toBeEnabled();
		const linear = cardOf(page, "Linear");
		await expect(linear).toContainText("Not connected");
		await expect(linear).toContainText("status and assignee");
		await expect(linear.getByRole("button", { name: "Connect Linear…" })).toBeEnabled();
	});

	test("reaches the page with g k, from the settings sidebar", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page);
		await page.goto("/settings/profile");
		await expect(page.getByRole("heading", { level: 1, name: "Profile" })).toBeVisible();
		await page.keyboard.press("g");
		await page.keyboard.press("k");
		await expect(page).toHaveURL(/\/settings\/connections$/);
		await expect(page.getByRole("link", { name: "Connections" })).toHaveAttribute(
			"aria-current",
			"page",
		);
	});

	test("connects GitHub: the webhook URL to paste, the steps, the fields; the card follows the event, not the response", async ({
		page,
		context,
	}) => {
		await context.grantPermissions(["clipboard-read", "clipboard-write"]);
		await page.setViewportSize({ width: 1440, height: 900 });
		const { stream, hub } = await openTab(page);
		await openConnections(page);

		await cardOf(page, "GitHub").getByRole("button", { name: "Connect GitHub…" }).click();
		const dialog = dialogOf(page, "Connect GitHub");
		await expect(dialog).toBeVisible();
		// What to paste into GitHub: the webhook URL (this hub's address), the permissions and the events.
		await expect(dialog.getByRole("textbox", { name: "Webhook URL" })).toHaveValue(
			/\/v1\/webhooks\/github$/,
		);
		await expect(dialog.getByText("public HTTPS address")).toBeVisible();
		for (const word of [
			"Pull requests",
			"Checks",
			"Metadata",
			"Pull request",
			"Check suite",
			"Check run",
		]) {
			await expect(dialog.getByText(word, { exact: true })).toBeVisible();
		}
		// Issues is both a permission and an event.
		await expect(dialog.getByText("Issues", { exact: true })).toHaveCount(2);
		await dialog.getByRole("button", { name: "Copy Webhook URL" }).click();
		await expect(dialog.getByRole("button", { name: "Copy Webhook URL" })).toContainText("Copied");
		expect(await page.evaluate(() => navigator.clipboard.readText())).toMatch(
			/\/v1\/webhooks\/github$/,
		);
		// Connect waits for every field.
		await expect(dialog.getByRole("button", { name: "Connect", exact: true })).toBeDisabled();

		await fillGitHub(page);
		await dialog.getByRole("button", { name: "Connect", exact: true }).click();

		await expect.poll(() => hub.created).toHaveLength(1);
		expect(hub.created[0]).toEqual({
			kind: "github",
			app_id: 123456,
			installation_id: 7890123,
			private_key: keyBody,
			webhook_secret: secret,
		});
		// The dialog is done with its secrets; the card changes with the event.
		await expect(dialog).toBeHidden();
		await expect(cardOf(page, "GitHub")).toContainText("Not connected");
		stream.publish(createdEvent(1, "con_1", "github"));
		const github = cardOf(page, "GitHub");
		await expect(github).toContainText("Connected");
		await expect(github).toContainText("Connected by Anna on Dec 1, 2026");
		await expect(github).toContainText("123456");
		await expect(github).toContainText("7890123");
		await expect(
			github.getByRole("button", { name: "Revoke the GitHub connection…" }),
		).toBeVisible();
		await expect(github.getByRole("button", { name: "Connect GitHub…" })).toHaveCount(0);

		// No secret in the command spy (types only) and none in a notice.
		const commands = await ran(page);
		expect(commands).toContain("create_connection");
		expect(JSON.stringify(commands)).not.toContain("example-");
		await expect(page.getByRole("alert")).toHaveCount(0);
	});

	test("generates a webhook secret to paste into GitHub too, and copies it", async ({
		page,
		context,
	}) => {
		await context.grantPermissions(["clipboard-read", "clipboard-write"]);
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page);
		await openConnections(page);
		await cardOf(page, "GitHub").getByRole("button", { name: "Connect GitHub…" }).click();
		const dialog = dialogOf(page, "Connect GitHub");
		const field = dialog.getByLabel("Webhook secret", { exact: true });
		await expect(field).toHaveAttribute("type", "password");
		await expect(field).toHaveAttribute("autocomplete", "off");
		await expect(dialog.getByRole("button", { name: "Copy Webhook secret" })).toBeDisabled();

		await dialog.getByRole("button", { name: "Generate" }).click();
		await expect(field).toHaveValue(/^[A-Za-z0-9_-]{43}$/);
		const generated = await field.inputValue();
		await dialog.getByRole("button", { name: "Copy Webhook secret" }).click();
		await expect(dialog.getByRole("button", { name: "Copy Webhook secret" })).toContainText(
			"Copied",
		);
		expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(generated);
	});

	test("lets the private key be pasted, shows only that it is there, and takes it back out", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page);
		await openConnections(page);
		await cardOf(page, "GitHub").getByRole("button", { name: "Connect GitHub…" }).click();
		const dialog = dialogOf(page, "Connect GitHub");

		await dialog.getByLabel("Private key").fill(keyBody);
		await expect(dialog.getByText("Private key ready (2 lines)")).toBeVisible();
		await expect(dialog.getByText("example-private-key-body-line-1")).toHaveCount(0);
		await dialog.getByRole("button", { name: "Remove the key" }).click();
		await expect(dialog.getByLabel("Private key")).toHaveValue("");
	});

	test("forgets everything typed when the dialog is closed", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page);
		await openConnections(page);
		await cardOf(page, "GitHub").getByRole("button", { name: "Connect GitHub…" }).click();
		let dialog = dialogOf(page, "Connect GitHub");
		await dialog.getByLabel("App id").fill("123456");
		await dialog.getByLabel("Webhook secret", { exact: true }).fill(secret);
		await dialog.getByRole("button", { name: "Cancel" }).click();
		await expect(dialog).toBeHidden();

		await cardOf(page, "GitHub").getByRole("button", { name: "Connect GitHub…" }).click();
		dialog = dialogOf(page, "Connect GitHub");
		await expect(dialog.getByLabel("App id")).toHaveValue("");
		await expect(dialog.getByLabel("Webhook secret", { exact: true })).toHaveValue("");
		await page.keyboard.press("Escape");
		await expect(dialog).toBeHidden();
	});

	test("connects Linear with the API key and the signing secret", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { stream, hub } = await openTab(page);
		await openConnections(page);

		await cardOf(page, "Linear").getByRole("button", { name: "Connect Linear…" }).click();
		const dialog = dialogOf(page, "Connect Linear");
		await expect(dialog.getByRole("textbox", { name: "Webhook URL" })).toHaveValue(
			/\/v1\/webhooks\/linear$/,
		);
		await expect(dialog.getByRole("listitem").filter({ hasText: "Comments" })).toBeVisible();
		await expect(dialog.getByLabel("API key")).toHaveAttribute("type", "password");
		await expect(dialog.getByRole("button", { name: "Generate" })).toHaveCount(0);
		await dialog.getByLabel("API key").fill(apiKey);
		await dialog.getByLabel("Webhook secret", { exact: true }).fill(secret);
		await dialog.getByRole("button", { name: "Connect", exact: true }).click();

		await expect
			.poll(() => hub.created)
			.toEqual([{ kind: "linear", api_key: apiKey, webhook_secret: secret }]);
		await expect(dialog).toBeHidden();
		stream.publish(createdEvent(1, "con_1", "linear"));
		const linear = cardOf(page, "Linear");
		await expect(linear).toContainText("Connected");
		await expect(linear).toContainText("acme");
		await expect(linear).toContainText("ENG, OPS");
		await expect(linear).toContainText("Only these teams' issues are linked.");
	});

	const problem = (code: string, status: number, hint: string) => ({
		type: "about:blank",
		title: `Hub says ${code}`,
		status,
		code,
		hint,
	});

	for (const [code, label, hint] of [
		["invalid_private_key", "Private key", "Use the .pem file GitHub made."],
		["invalid_github_app", "App id", "Check the App id and the installation id."],
		["invalid_webhook_secret", "Webhook secret", "Use 16 to 256 characters."],
	] as const) {
		test(`shows ${code} on the ${label} field with its hint, and keeps what was typed`, async ({
			page,
		}) => {
			await page.setViewportSize({ width: 1440, height: 900 });
			const { hub } = await openTab(page);
			await openConnections(page);
			await cardOf(page, "GitHub").getByRole("button", { name: "Connect GitHub…" }).click();
			const dialog = await fillGitHub(page);

			hub.problem = problem(code, 422, hint);
			await dialog.getByRole("button", { name: "Connect", exact: true }).click();
			const alert = dialog.getByRole("alert");
			await expect(alert).toContainText(hint);
			await expect(alert).toHaveCount(1);
			const field =
				label === "Private key"
					? dialog.getByText("Private key ready")
					: dialog.getByLabel(label, { exact: true });
			await expect(field).toBeVisible();
			if (label !== "Private key") {
				await expect(field).toHaveAttribute("aria-invalid", "true");
				await expect(field).toHaveAccessibleDescription(new RegExp(hint));
			}
			// No notice: the dialog says it. Typing again takes the complaint away.
			await expect(page.getByRole("status").filter({ hasText: code })).toHaveCount(0);
			if (label === "Webhook secret") {
				await field.fill(`${secret}-2`);
				await expect(alert).toHaveCount(0);
			}
			await expect(dialog).toBeVisible();
		});
	}

	test("shows invalid_api_key on the API key of Linear", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { hub } = await openTab(page);
		await openConnections(page);
		await cardOf(page, "Linear").getByRole("button", { name: "Connect Linear…" }).click();
		const dialog = dialogOf(page, "Connect Linear");
		await dialog.getByLabel("API key").fill(apiKey);
		await dialog.getByLabel("Webhook secret", { exact: true }).fill(secret);
		hub.problem = problem("invalid_api_key", 422, "Create a read-only key in Linear.");
		await dialog.getByRole("button", { name: "Connect", exact: true }).click();
		await expect(dialog.getByRole("alert")).toContainText("Create a read-only key in Linear.");
		await expect(dialog.getByLabel("API key")).toHaveAttribute("aria-invalid", "true");
	});

	test("shows connection_unverified on the form", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { hub } = await openTab(page);
		await openConnections(page);
		await cardOf(page, "GitHub").getByRole("button", { name: "Connect GitHub…" }).click();
		const dialog = await fillGitHub(page);
		hub.problem = problem("connection_unverified", 422, "The hub must reach api.github.com.");
		await dialog.getByRole("button", { name: "Connect", exact: true }).click();
		await expect(dialog.getByRole("alert")).toContainText("The hub must reach api.github.com.");
		for (const label of ["App id", "Installation id"]) {
			await expect(dialog.getByLabel(label)).not.toHaveAttribute("aria-invalid", "true");
		}
	});

	test("closes the dialog and shows the card when another admin was faster (connection_exists)", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { hub } = await openTab(page);
		await openConnections(page);
		await cardOf(page, "GitHub").getByRole("button", { name: "Connect GitHub…" }).click();
		const dialog = await fillGitHub(page);

		// Bob connected GitHub while Anna filled in the form.
		hub.connections.unshift(githubConnection({ created_by: bob.id }));
		hub.problem = problem("connection_exists", 409, "Revoke the active one first.");
		await dialog.getByRole("button", { name: "Connect", exact: true }).click();
		await expect(dialog).toBeHidden();
		const github = cardOf(page, "GitHub");
		await expect(github).toContainText("Connected by Bob on Dec 10, 2026");
	});

	test("explains the missing master key for the whole page and greys Connect out", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { hub } = await openTab(page);
		await openConnections(page);
		await cardOf(page, "Linear").getByRole("button", { name: "Connect Linear…" }).click();
		const dialog = dialogOf(page, "Connect Linear");
		await dialog.getByLabel("API key").fill(apiKey);
		await dialog.getByLabel("Webhook secret", { exact: true }).fill(secret);
		hub.problem = problem("master_key_missing", 409, "Set HUB_MASTER_KEY, see deploy/README.md.");
		await dialog.getByRole("button", { name: "Connect", exact: true }).click();
		await expect(dialog.getByRole("alert")).toContainText("Set HUB_MASTER_KEY");
		await dialog.getByRole("button", { name: "Cancel" }).click();

		const banner = page.getByRole("alert").filter({ hasText: "no master key" });
		await expect(banner).toContainText("This hub has no master key yet");
		await expect(banner).toContainText("Set HUB_MASTER_KEY, see deploy/README.md.");
		await expect(
			cardOf(page, "Linear").getByRole("button", { name: "Connect Linear…" }),
		).toBeDisabled();
		await expect(
			cardOf(page, "GitHub").getByRole("button", { name: "Connect GitHub…" }),
		).toBeDisabled();
	});

	test("shows who connected and when, what GitHub is, and revokes after asking, Cancel focused", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { stream, hub } = await openTab(page, [githubConnection(), linearConnection()]);
		await openConnections(page);

		const github = cardOf(page, "GitHub");
		await expect(github).toContainText("Connected by Anna on Dec 10, 2026");
		await expect(github).toContainText("App id");
		await expect(github).toContainText("123456");
		await expect(github).toContainText("Installation id");
		await expect(cardOf(page, "Linear")).toContainText("ENG, OPS");

		await github.getByRole("button", { name: "Revoke the GitHub connection…" }).click();
		const dialog = dialogOf(page, "Revoke the GitHub connection?");
		await expect(dialog).toContainText("erases the stored key and secret");
		await expect(dialog).toContainText("Revoke the App's key on GitHub too if it may have leaked.");
		await expect(dialog.getByRole("button", { name: "Cancel" })).toBeFocused();
		await dialog.getByRole("button", { name: "Cancel" }).click();
		await expect(dialog).toBeHidden();
		expect(hub.revoked).toEqual([]);

		await github.getByRole("button", { name: "Revoke the GitHub connection…" }).click();
		await dialogOf(page, "Revoke the GitHub connection?")
			.getByRole("button", { name: "Revoke", exact: true })
			.click();
		await expect.poll(() => hub.revoked).toEqual(["con_github"]);
		// The card changes with the event; the history keeps the revoked connection, newest first.
		await expect(github).toContainText("Connected");
		stream.publish(revokedEvent(1, "con_github", "github"));
		await expect(github).toContainText("Not connected");
		await expect(github.getByRole("button", { name: "Connect GitHub…" })).toBeVisible();
		await github.getByText("Revoked connections (1)").click();
		const history = github.getByTestId("connection-history");
		await expect(history).toHaveCount(1);
		await expect(history).toContainText("Revoked by Anna on Dec 11, 2026");
		await expect(history).toContainText("Connected by Anna on Dec 10, 2026");
		await expect(cardOf(page, "Linear")).toContainText("Connected");
	});

	test("sees a connection made with the CLI, and its revocation, without a reload", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { stream } = await openTab(page);
		await openConnections(page);
		await expect(cardOf(page, "Linear")).toContainText("Not connected");

		stream.publish(createdEvent(1, "con_cli", "linear"));
		await expect(cardOf(page, "Linear")).toContainText("Connected by Anna");
		stream.publish(revokedEvent(2, "con_cli", "linear"));
		await expect(cardOf(page, "Linear")).toContainText("Not connected");
		await expect(cardOf(page, "Linear")).toContainText("Revoked connections (1)");
	});

	test("sees whether the webhooks reach the hub, and the page reads it again while open (#651)", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await page.clock.install({ time: new Date("2026-12-11T12:00:00Z") });
		const { hub } = await openTab(page, [
			githubConnection(),
			linearConnection({
				last_delivery_at: "2026-12-11T09:00:00Z",
				last_rejected_at: "2026-12-11T11:00:00Z",
				last_rejected_reason: "invalid_signature",
			}),
		]);
		await openConnections(page);

		const github = cardOf(page, "GitHub").getByTestId("connection-health");
		await expect(github).toHaveAttribute("data-state", "noneYet");
		await expect(github).toContainText("No live events yet");
		await expect(github).toContainText("GitHub sends one when something changes");
		const linear = cardOf(page, "Linear").getByTestId("connection-health");
		await expect(linear).toContainText("Deliveries refused: wrong signature");
		await expect(linear).toContainText(
			"The webhook secret in Linear must be the one the hub holds.",
		);

		// Deliveries are no events a client sees: the page reads the connections again every few minutes.
		hub.connections = [
			githubConnection({ last_delivery_at: "2026-12-11T12:01:00Z" }),
			linearConnection({
				last_delivery_at: "2026-12-01T09:00:00Z",
				last_rejected_at: null,
				last_rejected_reason: null,
			}),
		];
		await page.clock.runFor(3 * 60_000);
		await expect(github).toHaveAttribute("data-state", "live");
		await expect(github).toHaveText("Live events");
		await expect(linear).toContainText("No live events since Dec 1, 2026");
	});

	test("sees a stray refused delivery as a note while verified ones arrive (#691)", async ({
		page,
	}) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await page.clock.install({ time: new Date("2026-12-11T12:00:00Z") });
		await openTab(page, [
			githubConnection({
				last_delivery_at: "2026-12-11T11:58:00Z",
				last_rejected_at: "2026-12-11T11:30:00Z",
				last_rejected_reason: "invalid_signature",
			}),
			linearConnection({
				last_delivery_at: "2026-12-11T09:00:00Z",
				last_rejected_at: "2026-12-11T11:00:00Z",
				last_rejected_reason: "invalid_signature",
			}),
		]);
		await openConnections(page);

		const github = cardOf(page, "GitHub").getByTestId("connection-health");
		await expect(github).toHaveAttribute("data-state", "live");
		await expect(github).toContainText("Live events");
		await expect(github).toContainText(
			"A delivery with a wrong signature was refused on Dec 11, 2026.",
		);
		// No verified delivery since the refusal, and the last one is hours old: that is the state.
		const linear = cardOf(page, "Linear").getByTestId("connection-health");
		await expect(linear).toHaveAttribute("data-state", "refused");
	});

	test("reads the connections again when the first read failed", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page);
		let fail = true;
		await page.route(
			(url) => url.pathname === "/v1/admin/connections",
			(route) =>
				fail && route.request().method() === "GET"
					? route.fulfill({
							status: 500,
							contentType: "application/problem+json",
							json: { type: "about:blank", title: "Boom", status: 500, code: "internal" },
						})
					: route.fallback(),
		);
		await page.goto("/settings/connections");
		await expect(page.getByText("Couldn't read the connections.")).toBeVisible();
		fail = false;
		await page.getByRole("button", { name: "Try again" }).click();
		await expect(cardOf(page, "GitHub")).toBeVisible();
	});
});

test.describe("a member", () => {
	test("doesn't see the section and is told it is for admins", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		await openTab(page, [githubConnection()], "member");
		await page.goto("/settings/profile");
		await expect(page.getByRole("heading", { level: 1, name: "Profile" })).toBeVisible();
		await expect(page.getByRole("link", { name: "Connections" })).toHaveCount(0);
		await page.goto("/settings/connections");
		await expect(page.getByText("Only admins of this hub can see this.")).toBeVisible();
		await expect(page.getByTestId("connections")).toHaveCount(0);
	});
});

test.describe("screenshots", () => {
	for (const theme of ["light", "dark", "high-contrast"] as const) {
		test(`the page and the dialog read in ${theme}`, async ({ page }) => {
			await page.setViewportSize({ width: 1440, height: 900 });
			await openTab(page, [
				githubConnection(),
				linearConnection({
					id: "con_old",
					status: "revoked",
					revoked_by: bob.id,
					revoked_at: "2026-12-05T09:00:00Z",
					created_at: "2026-12-01T09:00:00Z",
				}),
			]);
			await openConnections(page);
			await page.evaluate((value) => {
				document.documentElement.dataset.theme = value;
			}, theme);
			await page.screenshot({ path: screenshotPath(`650-connections-${theme}.png`) });
			await cardOf(page, "Linear").getByRole("button", { name: "Connect Linear…" }).click();
			await expect(dialogOf(page, "Connect Linear")).toBeVisible();
			await animationsDone(page);
			await page.screenshot({ path: screenshotPath(`650-connections-dialog-${theme}.png`) });
		});
	}

	for (const theme of ["light", "dark", "high-contrast"] as const) {
		test(`the webhook lines read in ${theme} (#651)`, async ({ page }) => {
			await page.setViewportSize({ width: 1440, height: 900 });
			await page.clock.setFixedTime(new Date("2026-12-11T12:00:00Z"));
			await openTab(page, [
				githubConnection({
					last_delivery_at: "2026-12-11T11:58:00Z",
					last_rejected_at: "2026-12-11T11:30:00Z",
					last_rejected_reason: "invalid_signature",
				}),
				linearConnection({
					last_rejected_at: "2026-12-11T11:00:00Z",
					last_rejected_reason: "invalid_signature",
				}),
			]);
			await openConnections(page);
			await expect(cardOf(page, "Linear")).toContainText("Deliveries refused");
			await expect(cardOf(page, "GitHub")).toContainText("was refused on Dec 11, 2026");
			await page.evaluate((value) => {
				document.documentElement.dataset.theme = value;
			}, theme);
			await page.screenshot({ path: screenshotPath(`651-connection-health-${theme}.png`) });
		});
	}

	test("the page and the GitHub dialog read at 390 px", async ({ page }) => {
		await page.setViewportSize({ width: 390, height: 844 });
		await openTab(page, [linearConnection()]);
		await page.goto("/settings/connections");
		await expect(cardOf(page, "GitHub")).toBeVisible();
		await page.screenshot({ path: screenshotPath("650-connections-390.png"), fullPage: true });
		await cardOf(page, "GitHub").getByRole("button", { name: "Connect GitHub…" }).click();
		await expect(dialogOf(page, "Connect GitHub")).toBeVisible();
		await animationsDone(page);
		await page.screenshot({ path: screenshotPath("650-connections-dialog-390.png") });
	});

	test("the dialog shows a problem on its field", async ({ page }) => {
		await page.setViewportSize({ width: 1440, height: 900 });
		const { hub } = await openTab(page);
		await openConnections(page);
		await cardOf(page, "GitHub").getByRole("button", { name: "Connect GitHub…" }).click();
		const dialog = await fillGitHub(page);
		hub.problem = problem("invalid_webhook_secret", 422, "Use 16 to 256 characters.");
		await dialog.getByRole("button", { name: "Connect", exact: true }).click();
		await expect(dialog.getByRole("alert")).toBeVisible();
		await animationsDone(page);
		await page.screenshot({ path: screenshotPath("650-connections-dialog-problem.png") });
	});

	function problem(code: string, status: number, hint: string) {
		return { type: "about:blank", title: `Hub says ${code}`, status, code, hint };
	}
});
