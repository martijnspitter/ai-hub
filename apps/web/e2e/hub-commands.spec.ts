// Settings → Hub → Commands (#738): the hub's own commands by extension. Admins turn any of them off and on again, the
// default set's included, and withdraw an extension someone offered (after a confirmation); members see the commands they
// have, read-only. The hub is a stateful fake (`mockHubExtensionsAdmin`): the writes answer like the real one, and only the
// events from the event stream change the page, as in the app.
import type { components } from "../src/shared/api/schema.gen";
import { expect, type Page, test } from "./fixtures";
import {
	bootstrapExample,
	hubEvent,
	mockCommands,
	mockHubExtensionsAdmin,
	mockLiveEventStream,
	mockServerInfo,
	mockSession,
	mockUsers,
} from "./hub-mocks";
import { screenshotPath } from "./screenshots";

type HubExtension = components["schemas"]["HubExtension"];
type Command = components["schemas"]["Command"];

const member = {
	...bootstrapExample,
	me: { ...bootstrapExample.me, user: { ...bootstrapExample.me.user, role: "member" as const } },
};

const defaults: HubExtension = {
	id: "hub",
	name: "Hub",
	version: "1.2.0",
	default: true,
	commands: [
		{
			id: "standup",
			kind: "prompt",
			title: "Write my standup",
			description: "Three lines on what my agent's threads did.",
			effects: "read",
			args: [],
			prompt: "Write **three lines** on what your threads did since {{arg.since}}.",
			enabled: true,
		},
		{
			id: "summarize",
			kind: "prompt",
			title: "Summarize this thread",
			description: "The thread so far: what was decided, what is open.",
			effects: "read",
			args: [],
			prompt: "Summarize {{thread}}.",
			enabled: true,
		},
	],
};

const oncall: HubExtension = {
	id: "acme-oncall",
	name: "On-call",
	version: "1.2.0",
	default: false,
	offered_by: bootstrapExample.me.user.id,
	offered_at: "2026-12-15T09:00:00Z",
	commands: [
		{
			id: "handover",
			kind: "prompt",
			title: "Write the on-call handover",
			description: "What happened this week, what is still open.",
			effects: "read",
			args: [],
			prompt: "Read the incidents of this week in {{thread}} and write the handover.",
			enabled: true,
		},
	],
};

const turnedOff = (seq: number, extension_id: string, command_id: string) =>
	hubEvent(seq, "command.turned_off", "org", { extension_id, command_id });
const turnedOn = (seq: number, extension_id: string, command_id: string) =>
	hubEvent(seq, "command.turned_on", "org", { extension_id, command_id });
const withdrawn = (seq: number, extension_id: string, version: string) =>
	hubEvent(seq, "extension.withdrawn", "org", { extension_id, version });

async function openAsAdmin(page: Page) {
	await mockServerInfo(page);
	await mockSession(page);
	await mockUsers(page, [bootstrapExample.me.user]);
	const stream = await mockLiveEventStream(page);
	const hub = await mockHubExtensionsAdmin(page, [defaults, oncall]);
	await page.goto("/settings/commands");
	await expect(page.getByRole("heading", { level: 1, name: "Commands" })).toBeVisible();
	return { stream, hub };
}

const section = (page: Page, name: string) =>
	page.getByTestId("hub-extension").filter({ has: page.getByRole("heading", { name }) });
const commandRow = (page: Page, key: string) =>
	page.locator(`[data-testid="hub-command"][data-command="${key}"]`);

test.describe("an admin", () => {
	test("sees the default set first, then what was offered, with its version and who offered it", async ({
		page,
	}) => {
		await openAsAdmin(page);
		await expect(page.getByTestId("hub-extension")).toHaveCount(2);
		expect(
			await page
				.getByTestId("hub-extension")
				.evaluateAll((sections) => sections.map((s) => s.getAttribute("data-extension"))),
		).toEqual(["hub", "acme-oncall"]);
		const hub = section(page, "Hub");
		await expect(hub).toContainText("Default");
		await expect(hub).toContainText("v1.2.0");
		await expect(hub.getByRole("button", { name: /^Withdraw/ })).toHaveCount(0);
		const offered = section(page, "On-call");
		await expect(offered).toContainText("Offered by Anna · Dec 15, 2026");
		await expect(offered.getByRole("button", { name: "Withdraw On-call" })).toBeVisible();
		await expect(page.getByTestId("hub-commands")).toContainText("hub extension offer <folder>");
	});

	test("turns a default command off, and on again: the switch follows the hub's events", async ({
		page,
	}) => {
		const { stream, hub } = await openAsAdmin(page);
		const standup = page.getByRole("switch", { name: "Write my standup" });
		await expect(standup).toBeChecked();

		await standup.click();
		await expect.poll(() => hub.calls).toEqual(["enabled:hub/standup:false"]);
		stream.publish(turnedOff(10, "hub", "standup"));
		await expect(standup).not.toBeChecked();
		await expect(commandRow(page, "hub/standup")).toContainText("Off");
		await expect(page.getByRole("switch", { name: "Summarize this thread" })).toBeChecked();

		await standup.click();
		await expect
			.poll(() => hub.calls)
			.toEqual(["enabled:hub/standup:false", "enabled:hub/standup:true"]);
		stream.publish(turnedOn(11, "hub", "standup"));
		await expect(standup).toBeChecked();
		await expect(commandRow(page, "hub/standup")).toContainText("On");
	});

	test("a refused switch stays as it was and says why", async ({ page }) => {
		const { hub } = await openAsAdmin(page);
		hub.problem = {
			type: "about:blank",
			title: "Forbidden",
			status: 403,
			code: "admin_required",
			detail: "Only admins can do this.",
			hint: "Ask an admin of this hub.",
		};
		const standup = page.getByRole("switch", { name: "Write my standup" });
		await standup.click();
		await expect(page.getByText("Ask an admin of this hub.")).toBeVisible();
		await expect(standup).toBeChecked();
	});

	test("withdraws an offered extension after a confirmation; it leaves when the hub says so", async ({
		page,
	}) => {
		const { stream, hub } = await openAsAdmin(page);
		await section(page, "On-call").getByRole("button", { name: "Withdraw On-call" }).click();
		const dialog = page.getByRole("dialog", { name: "Withdraw On-call?" });
		await expect(dialog).toContainText("Offering it again needs a newer version.");
		await expect(dialog.getByRole("button", { name: "Cancel" })).toBeFocused();
		await dialog.getByRole("button", { name: "Cancel" }).click();
		await expect(dialog).toBeHidden();
		expect(hub.calls).toEqual([]);

		await section(page, "On-call").getByRole("button", { name: "Withdraw On-call" }).click();
		await page
			.getByRole("dialog", { name: "Withdraw On-call?" })
			.getByRole("button", { name: "Withdraw" })
			.click();
		await expect.poll(() => hub.calls).toEqual(["withdraw:acme-oncall"]);
		stream.publish(withdrawn(12, "acme-oncall", "1.2.0"));
		await expect(section(page, "On-call")).toHaveCount(0);
		await expect(page.getByTestId("hub-commands")).toContainText("No extension offered yet");
	});

	test("reads the list again when an extension is offered", async ({ page }) => {
		const { stream, hub } = await openAsAdmin(page);
		await expect(page.getByTestId("hub-extension")).toHaveCount(2);
		hub.extensions = [
			defaults,
			{ ...oncall, version: "1.3.0" },
			{ ...oncall, id: "acme-release", name: "Release", version: "0.1.0" },
		];
		stream.publish(
			hubEvent(13, "extension.offered", "org", {
				extension_id: "acme-release",
				name: "Release",
				version: "0.1.0",
			}),
		);
		await expect(page.getByTestId("hub-extension")).toHaveCount(3);
		await expect(section(page, "On-call")).toContainText("v1.3.0");
	});

	test("shows a command's prompt when asked, folded at first", async ({ page }) => {
		await openAsAdmin(page);
		const row = commandRow(page, "hub/standup");
		await expect(row.getByText("three lines", { exact: true })).toBeHidden();
		await row.getByText("Show prompt").click();
		await expect(row.getByText("three lines", { exact: true })).toBeVisible();
	});

	test("a failing read says so and retries", async ({ page }) => {
		const { hub } = await openAsAdmin(page);
		await expect(page.getByTestId("hub-extension")).toHaveCount(2);
		let fail = true;
		await page.route(
			(url) => url.pathname === "/v1/admin/extensions",
			(route) =>
				fail
					? route.fulfill({
							status: 500,
							contentType: "application/problem+json",
							json: { type: "about:blank", title: "Broken", status: 500, code: "internal" },
						})
					: route.fulfill({ json: { data: hub.extensions, next_cursor: null } }),
		);
		await page.reload();
		await expect(page.getByTestId("hub-commands")).toContainText(
			"Couldn't read the hub's commands.",
		);
		fail = false;
		await page.getByTestId("hub-commands").getByRole("button", { name: "Try again" }).click();
		await expect(page.getByTestId("hub-extension")).toHaveCount(2);
	});
});

const catalog: Command[] = [
	{
		extension_id: "hub",
		extension_name: "Hub",
		source: "hub",
		id: "standup",
		kind: "prompt",
		title: "Write my standup",
		description: "Three lines on what my agent's threads did.",
		effects: "read",
		args: [],
		prompt: "Write **three lines** on what your threads did.",
	},
	{
		extension_id: "acme-oncall",
		extension_name: "On-call",
		source: "hub",
		id: "handover",
		kind: "prompt",
		title: "Write the on-call handover",
		description: "What happened this week, what is still open.",
		effects: "read",
		args: [],
		prompt: "Write the handover.",
	},
	{
		extension_id: "acme-flow",
		extension_name: "Acme flow",
		source: "linked",
		id: "gate",
		kind: "prompt",
		title: "Is this needed?",
		description: "Asks whether a ticket still needs doing.",
		effects: "read",
		args: [],
	},
];

async function openAsMember(page: Page, commands: Command[] = catalog) {
	await mockServerInfo(page);
	await mockSession(page, member);
	const stream = await mockLiveEventStream(page);
	await mockCommands(page, commands);
	await page.goto("/settings/commands");
	await expect(page.getByRole("heading", { level: 1, name: "Commands" })).toBeVisible();
	return stream;
}

test.describe("a member", () => {
	test("sees the hub's commands they have, by extension, read-only", async ({ page }) => {
		await openAsMember(page);
		await expect(page.getByTestId("hub-extension")).toHaveCount(2);
		await expect(section(page, "Hub")).toContainText("Write my standup");
		await expect(section(page, "On-call")).toContainText("Write the on-call handover");
		// A linked command is theirs, not the hub's.
		await expect(page.getByTestId("hub-commands")).not.toContainText("Is this needed?");
		await expect(page.getByRole("switch")).toHaveCount(0);
		await expect(page.getByRole("button", { name: /^Withdraw/ })).toHaveCount(0);
		await expect(page.getByTestId("hub-commands")).toContainText("Admins turn them on and off.");
		await commandRow(page, "hub/standup").getByText("Show prompt").click();
		await expect(
			commandRow(page, "hub/standup").getByText("three lines", { exact: true }),
		).toBeVisible();
	});

	test("a command an admin turns off leaves the list", async ({ page }) => {
		const stream = await openAsMember(page);
		await expect(commandRow(page, "hub/standup")).toBeVisible();
		await mockCommands(page, catalog.slice(1));
		stream.publish(turnedOff(20, "hub", "standup"));
		await expect(commandRow(page, "hub/standup")).toHaveCount(0);
		await expect(commandRow(page, "acme-oncall/handover")).toBeVisible();
	});

	test("says so when an admin turned every one off", async ({ page }) => {
		await openAsMember(page, []);
		await expect(page.getByTestId("hub-commands")).toContainText(
			"The hub has no commands for you right now",
		);
	});
});

test.describe("screenshots", () => {
	for (const theme of ["light", "dark", "high-contrast"] as const) {
		test(`the page reads in ${theme}`, async ({ page }) => {
			await page.setViewportSize({ width: 1440, height: 900 });
			const { stream } = await openAsAdmin(page);
			stream.publish(turnedOff(10, "hub", "standup"));
			await expect(page.getByRole("switch", { name: "Write my standup" })).not.toBeChecked();
			await commandRow(page, "hub/summarize").getByText("Show prompt").click();
			await page.evaluate((value) => {
				document.documentElement.dataset.theme = value;
			}, theme);
			await page.screenshot({ path: screenshotPath(`738-hub-commands-${theme}.png`) });
		});
	}
});
