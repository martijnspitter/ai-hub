import { describe, expect, it } from "vitest";
import type {
	ConnectionDraft,
	ConnectionFailure,
	OrgConnection,
} from "../../types/connections.types";
import {
	canConnect,
	errorTargetOf,
	lineCountOf,
	toBlockedNotice,
	toConnectionCards,
	toConnectionDialog,
	toConnectionMessage,
	toRevokeDialog,
	webhookUrlOf,
} from "../connections.mapper";

const github: OrgConnection = {
	id: "con_gh",
	kind: "github",
	status: "active",
	appId: 123456,
	installationId: 7890123,
	workspace: "",
	teams: [],
	createdBy: { id: "usr_anna", name: "Anna" },
	createdAt: "2026-12-10T09:00:00Z",
	revokedBy: null,
	revokedAt: null,
	lastDeliveryAt: null,
	lastRejectedAt: null,
	lastRejectedReason: null,
};
const NOW = Date.parse("2026-12-11T12:00:00Z");
const linear: OrgConnection = {
	...github,
	id: "con_lin",
	kind: "linear",
	appId: 0,
	installationId: 0,
	workspace: "acme",
	teams: ["ENG", "OPS"],
};
const revoked = (id: string, revokedAt: string, by = "Bob"): OrgConnection => ({
	...github,
	id,
	status: "revoked",
	revokedBy: { id: "usr_bob", name: by },
	revokedAt,
});

describe("the webhook line of a connected card (#651)", () => {
	const ago = (ms: number) => new Date(NOW - ms).toISOString();
	const HOUR = 3_600_000;
	const MINUTE = 60_000;

	it("says nothing came yet right after connecting, with what to check", () => {
		const [gh] = toConnectionCards([github], NOW);
		expect(gh?.health).toMatchObject({
			state: "noneYet",
			tone: "neutral",
			text: "No live events yet",
		});
		expect(gh?.health?.hint).toContain("GitHub sends one when something changes");
		expect(gh?.health?.hint).toContain("webhook URL and secret");
	});

	it("says live events with a verified delivery in the last 24 hours", () => {
		const [gh] = toConnectionCards([{ ...github, lastDeliveryAt: ago(HOUR) }], NOW);
		expect(gh?.health).toMatchObject({
			state: "live",
			tone: "success",
			text: "Live events",
			hint: "",
		});
	});

	it("says since when nothing came when the last delivery is older than a day", () => {
		const [, lin] = toConnectionCards([{ ...linear, lastDeliveryAt: "2026-12-01T08:00:00Z" }], NOW);
		expect(lin?.health).toMatchObject({
			state: "quiet",
			tone: "warning",
			text: "No live events since Dec 1, 2026",
		});
		expect(lin?.health?.hint).toContain("Linear");
	});

	it("says deliveries are refused for a wrong signature, with the fix, when the refusal is the newer", () => {
		const refused = {
			...github,
			lastDeliveryAt: ago(2 * HOUR),
			lastRejectedAt: ago(HOUR),
			lastRejectedReason: "invalid_signature",
		};
		const [gh] = toConnectionCards([refused], NOW);
		expect(gh?.health).toMatchObject({
			state: "refused",
			tone: "danger",
			text: "Deliveries refused: wrong signature",
		});
		expect(gh?.health?.hint).toContain("webhook secret in GitHub must be the one the hub holds");
	});

	it("is live again once a verified delivery came after the refusal", () => {
		const fixed = {
			...linear,
			lastDeliveryAt: ago(HOUR),
			lastRejectedAt: ago(2 * HOUR),
			lastRejectedReason: "invalid_signature",
		};
		expect(toConnectionCards([fixed], NOW)[1]?.health?.state).toBe("live");
	});

	// #691: the same cases as the CLI's TestTheWebhookLineHasFourStates (connections_test.go); keep the two in step.
	describe("a refusal is the state only when no verified delivery answers it within an hour", () => {
		const cases = [
			{
				name: "never verified, refused",
				delivered: null,
				rejected: ago(MINUTE),
				state: "refused",
				hint: "must be the one the hub holds",
			},
			{
				name: "refused, none since, the last verified an hour old or more",
				delivered: ago(2 * HOUR),
				rejected: ago(MINUTE),
				state: "refused",
				hint: "must be the one the hub holds",
			},
			{
				name: "refused, none since, the last verified recent",
				delivered: ago(10 * MINUTE),
				rejected: ago(MINUTE),
				state: "live",
				hint: "A delivery with a wrong signature was refused on Dec 11, 2026.",
			},
			{
				name: "a stray refusal between verified deliveries",
				delivered: ago(MINUTE),
				rejected: ago(HOUR),
				state: "live",
				hint: "A delivery with a wrong signature was refused on Dec 11, 2026.",
			},
			{
				name: "a refusal more than a day ago",
				delivered: ago(MINUTE),
				rejected: ago(48 * HOUR),
				state: "live",
				hint: "",
			},
		] as const;
		for (const c of cases) {
			it(c.name, () => {
				const [gh] = toConnectionCards(
					[
						{
							...github,
							lastDeliveryAt: c.delivered,
							lastRejectedAt: c.rejected,
							lastRejectedReason: "invalid_signature",
						},
					],
					NOW,
				);
				expect(gh?.health?.state).toBe(c.state);
				if (c.hint) {
					expect(gh?.health?.hint).toContain(c.hint);
				} else {
					expect(gh?.health?.hint).toBe("");
				}
			});
		}

		it("keeps the badge live and says the URL is public in the note", () => {
			const stray = {
				...github,
				lastDeliveryAt: ago(MINUTE),
				lastRejectedAt: ago(HOUR),
				lastRejectedReason: "invalid_signature",
			};
			expect(toConnectionCards([stray], NOW)[0]?.health).toMatchObject({
				tone: "success",
				text: "Live events",
			});
			expect(toConnectionCards([stray], NOW)[0]?.health?.hint).toContain(
				"the webhook URL is public",
			);
		});

		it("names a stray refusal for the time, or by the hub's code", () => {
			const stale = {
				...linear,
				lastDeliveryAt: ago(MINUTE),
				lastRejectedAt: ago(HOUR),
				lastRejectedReason: "stale_delivery",
			};
			expect(toConnectionCards([stale], NOW)[1]?.health?.hint).toContain(
				"A delivery stamped with the wrong time was refused on Dec 11, 2026.",
			);
			const other = { ...stale, lastRejectedReason: "something_new" };
			expect(toConnectionCards([other], NOW)[1]?.health?.hint).toContain(
				"A delivery was refused on Dec 11, 2026.",
			);
		});
	});

	it("names a clock that is off, and any other refusal by the hub's code", () => {
		const stale = { ...linear, lastRejectedAt: ago(HOUR), lastRejectedReason: "stale_delivery" };
		expect(toConnectionCards([stale], NOW)[1]?.health?.text).toBe(
			"Deliveries refused: the time is off",
		);
		const other = { ...linear, lastRejectedAt: ago(HOUR), lastRejectedReason: "something_new" };
		expect(toConnectionCards([other], NOW)[1]?.health?.text).toBe("Deliveries refused");
	});

	it("has no line for a service that isn't connected", () => {
		expect(toConnectionCards([], NOW)[0]?.health).toBeNull();
	});
});

describe("toConnectionCards", () => {
	it("always has a card for GitHub and one for Linear, not connected with what it would give", () => {
		const [gh, lin] = toConnectionCards([], NOW);
		expect(gh).toMatchObject({ kind: "github", title: "GitHub", state: "none", revokeData: null });
		expect(lin).toMatchObject({ kind: "linear", title: "Linear", state: "none", revokeData: null });
		expect(gh?.gives).toContain("live state");
		expect(lin?.gives).toContain("Linear comments");
		expect(gh?.facts).toEqual([]);
		expect(gh?.composeData).toEqual({ kind: "github" });
	});

	it("shows a connected GitHub with who connected it and when, the App id and the installation id", () => {
		const [gh] = toConnectionCards([github], NOW);
		expect(gh).toMatchObject({
			state: "connected",
			connectedBy: "Connected by Anna on Dec 10, 2026",
			revokeData: { id: "con_gh", kind: "github" },
			note: "",
		});
		expect(gh?.facts).toEqual([
			{ label: "App id", value: "123456" },
			{ label: "Installation id", value: "7890123" },
		]);
	});

	it("shows a connected Linear with its workspace, the teams it reads and why only those", () => {
		const [, lin] = toConnectionCards([linear], NOW);
		expect(lin?.facts).toEqual([
			{ label: "Address", value: "linear.app/acme" },
			{ label: "Teams", value: "ENG, OPS" },
		]);
		expect(lin?.note).toBe("Only these teams' issues are linked.");
	});

	it("leaves out who when the hub no longer knows them", () => {
		const [gh] = toConnectionCards([{ ...github, createdBy: { id: "usr_gone", name: "" } }], NOW);
		expect(gh?.connectedBy).toBe("Connected on Dec 10, 2026");
	});

	it("folds revoked connections under their own card, newest revocation first, and the card is not connected", () => {
		const [gh, lin] = toConnectionCards(
			[
				revoked("con_old", "2026-12-05T09:00:00Z"),
				revoked("con_new", "2026-12-11T09:00:00Z", "Anna"),
				linear,
			],
			NOW,
		);
		expect(gh?.state).toBe("none");
		expect(gh?.history.map((h) => h.text)).toEqual([
			"Revoked by Anna on Dec 11, 2026",
			"Revoked by Bob on Dec 5, 2026",
		]);
		expect(gh?.history[0]?.connected).toBe("Connected by Anna on Dec 10, 2026");
		expect(gh?.historyTitle).toBe("Revoked connections (2)");
		expect(lin?.history).toEqual([]);
	});

	it("shows an active connection beside the history of an earlier, revoked one", () => {
		const [gh] = toConnectionCards([github, revoked("con_old", "2026-12-05T09:00:00Z")], NOW);
		expect(gh?.state).toBe("connected");
		expect(gh?.history).toHaveLength(1);
	});
});

const draft = (change: Partial<ConnectionDraft> = {}): ConnectionDraft => ({
	kind: "github",
	appId: "",
	installationId: "",
	privateKey: "",
	apiKey: "",
	webhookSecret: "",
	failure: null,
	...change,
});
const failure = (code: string): ConnectionFailure => ({
	code,
	title: `The hub says ${code}`,
	hint: "Do this.",
});

describe("toConnectionDialog", () => {
	it("builds the GitHub webhook URL from the hub's address and lists the permissions and events to tick", () => {
		const dialog = toConnectionDialog(draft(), "https://hub.acme.test");
		expect(dialog.title).toBe("Connect GitHub");
		expect(dialog.webhookUrl.value).toBe("https://hub.acme.test/v1/webhooks/github");
		expect(dialog.permissions).toEqual(["Pull requests", "Issues", "Checks", "Metadata"]);
		expect(dialog.events).toEqual(["Pull request", "Issues", "Check suite", "Check run"]);
		expect(dialog.fields.map((f) => f.id)).toEqual([
			"appId",
			"installationId",
			"privateKey",
			"webhookSecret",
		]);
		expect(dialog.webhookNote).toContain("public HTTPS address");
	});

	it("asks Linear for the API key and the signing secret, with the Linear webhook URL and data change types", () => {
		const dialog = toConnectionDialog(draft({ kind: "linear" }), "https://hub.acme.test");
		expect(dialog.title).toBe("Connect Linear");
		expect(dialog.webhookUrl.value).toBe("https://hub.acme.test/v1/webhooks/linear");
		expect(dialog.permissions).toEqual([]);
		expect(dialog.events).toEqual(["Issues", "Comments"]);
		expect(dialog.fields.map((f) => f.id)).toEqual(["apiKey", "webhookSecret"]);
	});

	it("makes the keys and secrets password fields and the ids plain ones", () => {
		const types = Object.fromEntries(
			toConnectionDialog(draft(), "https://h").fields.map((f) => [f.id, f.inputType]),
		);
		expect(types).toEqual({
			appId: "text",
			installationId: "text",
			privateKey: "password",
			webhookSecret: "password",
		});
	});

	it.each([
		["invalid_private_key", "privateKey"],
		["invalid_github_app", "appId"],
		["invalid_webhook_secret", "webhookSecret"],
	])("puts %s on the %s field, with its hint", (code, field) => {
		const dialog = toConnectionDialog(draft({ failure: failure(code) }), "https://h");
		const on = dialog.fields.find((f) => f.error !== null);
		expect(on?.id).toBe(field);
		expect(on?.error?.hint).toBe("Do this.");
		expect(on?.describedBy).toContain(on?.errorId);
		expect(dialog.formError).toBeNull();
	});

	it("puts invalid_api_key on the API key of Linear", () => {
		const dialog = toConnectionDialog(
			draft({ kind: "linear", failure: failure("invalid_api_key") }),
			"https://h",
		);
		expect(dialog.fields.find((f) => f.error)?.id).toBe("apiKey");
	});

	it.each([
		"connection_unverified",
		"master_key_missing",
		"hub_unreachable",
		"idempotency_conflict",
	])("puts %s on the form", (code) => {
		const dialog = toConnectionDialog(draft({ failure: failure(code) }), "https://h");
		expect(dialog.fields.every((f) => f.error === null)).toBe(true);
		expect(dialog.formError?.hint).toBe("Do this.");
	});

	it("counts the lines of the key but never carries it", () => {
		const dialog = toConnectionDialog(
			draft({ privateKey: "example-line-one\nexample-line-two\n\n" }),
			"https://h",
		);
		expect(dialog.privateKeyLines).toBe(2);
		expect(dialog.fields.find((f) => f.id === "privateKey")?.value).toBe(
			"example-line-one\nexample-line-two\n\n",
		);
	});
});

describe("canConnect", () => {
	const github = draft({
		appId: "123456",
		installationId: "7890123",
		privateKey: "example-private-key-body",
		webhookSecret: "example-webhook-secret-0123456789",
	});
	it("needs every field of the service", () => {
		expect(canConnect(github)).toBe(true);
		expect(canConnect({ ...github, privateKey: "" })).toBe(false);
		expect(canConnect({ ...github, webhookSecret: " " })).toBe(false);
		expect(canConnect(draft({ kind: "linear", apiKey: "k", webhookSecret: "s" }))).toBe(true);
		expect(canConnect(draft({ kind: "linear", apiKey: "k" }))).toBe(false);
	});
	it("wants digits for the ids", () => {
		expect(canConnect({ ...github, appId: "12a" })).toBe(false);
		expect(canConnect({ ...github, installationId: "" })).toBe(false);
	});
});

describe("errors and copy", () => {
	it("targets the four fields the hub can be unhappy about and the form for the rest", () => {
		expect(errorTargetOf("invalid_private_key")).toBe("privateKey");
		expect(errorTargetOf("connection_unverified")).toBe("form");
		expect(errorTargetOf("something_new")).toBe("form");
	});
	it("uses our words for the codes we know and the hub's title for any other, always with the hint", () => {
		expect(toConnectionMessage(failure("invalid_api_key"))).toEqual({
			message: "Linear doesn't accept this API key.",
			hint: "Do this.",
		});
		expect(toConnectionMessage(failure("something_new")).message).toBe(
			"The hub says something_new",
		);
	});
	it("explains the missing master key on the page, with the hub's hint", () => {
		expect(toBlockedNotice(failure("master_key_missing"))).toMatchObject({
			title: "This hub has no master key yet",
			hint: "Do this.",
		});
	});
	it("asks before a revocation and says what is erased", () => {
		expect(toRevokeDialog({ id: "con_gh", kind: "github" })).toEqual({
			title: "Revoke the GitHub connection?",
			description:
				"The hub stops reading GitHub, erases the stored key and secret, and threads show no live state. Revoke the App's key on GitHub too if it may have leaked.",
		});
		expect(toRevokeDialog(null)).toEqual({ title: "", description: "" });
	});
	it("builds webhook URLs and counts key lines", () => {
		expect(webhookUrlOf("http://localhost:8080", "linear")).toBe(
			"http://localhost:8080/v1/webhooks/linear",
		);
		expect(lineCountOf("a\n\n b \n")).toBe(2);
	});
});
