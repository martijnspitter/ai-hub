import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { OrgConnection } from "../../types/connections.types";
import {
	connectionDraftChanged,
	connectionRevocationChanged,
	connectionsLoaded,
	connectionsReducer,
	selectConnectionDraft,
	selectConnectionRevocation,
	selectConnections,
	selectMasterKeyMissing,
} from "../connections.slice";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const bob = { type: "user", id: "usr_bob", handle: "bob", display_name: "Bob" } as const;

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
const linear: OrgConnection = {
	...github,
	id: "con_lin",
	kind: "linear",
	appId: 0,
	installationId: 0,
	workspace: "acme",
	teams: ["ENG", "OPS"],
	createdAt: "2026-12-11T09:00:00Z",
};

let seq = 0;
const event = (
	type: string,
	payload: HubEvent["payload"],
	actor: HubEvent["actor"] = anna,
): HubEvent => ({
	seq: ++seq,
	id: `evt_${seq}`,
	type,
	occurred_at: "2026-12-12T09:00:00Z",
	actor,
	subject: "connection:con_x",
	payload,
});
const created = (id: string, kind: string, extra: Record<string, unknown> = {}) =>
	event("connection.created", {
		connection_id: id,
		kind,
		app_id: kind === "github" ? 1 : 0,
		installation_id: kind === "github" ? 2 : 0,
		...extra,
	});
const revoked = (id: string, kind: string, actor: HubEvent["actor"] = bob) =>
	event("connection.revoked", { connection_id: id, kind }, actor);

const start = () => connectionsReducer(undefined, { type: "init" });
const root = (state: ReturnType<typeof start>) => ({ connections: state });
const loaded = () => connectionsReducer(start(), connectionsLoaded([github, linear]));

describe("connections slice: the list", () => {
	it("starts unread, lists newest first once read and forgets it on sign out", () => {
		expect(selectConnections(root(start()))).toBeNull();
		expect(selectConnections(root(loaded()))?.map((c) => c.id)).toEqual(["con_lin", "con_gh"]);
		expect(selectConnections(root(connectionsReducer(loaded(), signedOut())))).toBeNull();
	});

	it("adds a connection when connection.created arrives, with who made it and when", () => {
		const next = connectionsReducer(start(), connectionsLoaded([github]));
		const after = connectionsReducer(
			next,
			eventsReceived([created("con_lin", "linear", { workspace: "acme", teams: ["ENG"] })]),
		);
		const added = selectConnections(root(after))?.find((c) => c.id === "con_lin");
		expect(added).toMatchObject({
			kind: "linear",
			status: "active",
			workspace: "acme",
			teams: ["ENG"],
			createdBy: { id: "usr_anna", name: "Anna" },
			createdAt: "2026-12-12T09:00:00Z",
		});
	});

	it("keeps what a read said of the webhook when connection.created arrives late (#651)", () => {
		const heard = { ...github, lastDeliveryAt: "2026-12-12T08:00:00Z" };
		const next = connectionsReducer(start(), connectionsLoaded([heard]));
		const after = connectionsReducer(next, eventsReceived([created("con_gh", "github")]));
		expect(selectConnections(root(after))?.[0]?.lastDeliveryAt).toBe("2026-12-12T08:00:00Z");
		const reread = connectionsReducer(
			after,
			connectionsLoaded([{ ...heard, lastRejectedAt: "2026-12-12T09:30:00Z" }]),
		);
		expect(selectConnections(root(reread))?.[0]?.lastRejectedAt).toBe("2026-12-12T09:30:00Z");
	});

	it("merges by id: a repeated event changes nothing", () => {
		const once = connectionsReducer(loaded(), eventsReceived([created("con_new", "github")]));
		const twice = connectionsReducer(once, eventsReceived([created("con_new", "github")]));
		expect(selectConnections(root(twice))).toHaveLength(3);
	});

	it("marks a connection revoked by whom and when, and keeps it", () => {
		const after = connectionsReducer(loaded(), eventsReceived([revoked("con_gh", "github")]));
		expect(selectConnections(root(after))?.find((c) => c.id === "con_gh")).toMatchObject({
			status: "revoked",
			revokedBy: { id: "usr_bob", name: "Bob" },
			revokedAt: "2026-12-12T09:00:00Z",
		});
	});

	it("never lets a snapshot older than the revoking event bring a connection back", () => {
		const after = connectionsReducer(loaded(), eventsReceived([revoked("con_gh", "github")]));
		const reread = connectionsReducer(after, connectionsLoaded([github]));
		expect(selectConnections(root(reread))?.find((c) => c.id === "con_gh")?.status).toBe("revoked");
	});

	it("ignores events before the list was read: the read brings them", () => {
		const after = connectionsReducer(start(), eventsReceived([created("con_gh", "github")]));
		expect(selectConnections(root(after))).toBeNull();
	});
});

describe("connections slice: the Connect dialog's draft", () => {
	const open = () =>
		connectionsReducer(
			start(),
			connectionDraftChanged({ scope: "s1", change: { kind: "github" } }),
		);
	const draftOf = (state: ReturnType<typeof start>, scope = "s1") =>
		selectConnectionDraft(root(state), scope);

	it("opens empty for a kind and takes what is typed", () => {
		expect(draftOf(open())).toEqual({
			kind: "github",
			appId: "",
			installationId: "",
			privateKey: "",
			apiKey: "",
			webhookSecret: "",
			failure: null,
		});
		const typed = connectionsReducer(
			open(),
			connectionDraftChanged({ scope: "s1", change: { appId: "123" } }),
		);
		expect(draftOf(typed)).toMatchObject({ kind: "github", appId: "123" });
	});

	it("ignores an edit while no dialog is open", () => {
		const after = connectionsReducer(
			start(),
			connectionDraftChanged({
				scope: "s1",
				change: { webhookSecret: "example-webhook-secret-1" },
			}),
		);
		expect(draftOf(after)).toBeNull();
	});

	it("keeps the dialogs of two views apart", () => {
		const both = connectionsReducer(
			open(),
			connectionDraftChanged({ scope: "s2", change: { kind: "linear" } }),
		);
		expect(draftOf(both, "s1")?.kind).toBe("github");
		expect(draftOf(both, "s2")?.kind).toBe("linear");
	});

	const secrets = {
		privateKey: "example-private-key-body",
		apiKey: "example-api-key-0123",
		webhookSecret: "example-webhook-secret-0123456789",
	};
	const filled = () =>
		connectionsReducer(open(), connectionDraftChanged({ scope: "s1", change: secrets }));

	it("drops every secret when the dialog is cancelled or Connect succeeded (change: null)", () => {
		expect(draftOf(filled())?.webhookSecret).toBe(secrets.webhookSecret);
		const closed = connectionsReducer(
			filled(),
			connectionDraftChanged({ scope: "s1", change: null }),
		);
		expect(draftOf(closed)).toBeNull();
		expect(JSON.stringify(closed)).not.toContain("example-");
	});

	it("drops every secret when the view unmounts", () => {
		const ended = connectionsReducer(filled(), viewScopeEnded("s1"));
		expect(draftOf(ended)).toBeNull();
		expect(JSON.stringify(ended)).not.toContain("example-");
	});

	it("drops every secret on sign out", () => {
		expect(JSON.stringify(connectionsReducer(filled(), signedOut()))).not.toContain("example-");
	});

	it("never copies a secret into anything but the draft, whatever the hub answers", () => {
		const failed = connectionsReducer(
			filled(),
			connectionDraftChanged({
				scope: "s1",
				change: {
					failure: { code: "invalid_webhook_secret", title: "Invalid", hint: "16 to 256." },
				},
			}),
		);
		const { drafts, ...rest } = failed;
		expect(JSON.stringify(rest)).not.toContain("example-");
		expect(drafts.s1?.webhookSecret).toBe(secrets.webhookSecret);
	});

	it("keeps what was typed when the hub refuses, shows its answer, and clears it with the next edit", () => {
		const failure = { code: "invalid_api_key", title: "Invalid key", hint: "Use a read-only key." };
		const refused = connectionsReducer(
			filled(),
			connectionDraftChanged({ scope: "s1", change: { failure } }),
		);
		expect(draftOf(refused)).toMatchObject({ failure, apiKey: secrets.apiKey });
		const typed = connectionsReducer(
			refused,
			connectionDraftChanged({ scope: "s1", change: { apiKey: "x" } }),
		);
		expect(draftOf(typed)?.failure).toBeNull();
	});
});

describe("connections slice: master key missing", () => {
	const failure = { code: "master_key_missing", title: "No key", hint: "Set HUB_MASTER_KEY." };
	const blocked = () =>
		connectionsReducer(
			connectionsReducer(
				start(),
				connectionDraftChanged({ scope: "s1", change: { kind: "github" } }),
			),
			connectionDraftChanged({ scope: "s1", change: { failure } }),
		);

	it("remembers the hub said so for the whole page, even after the dialog closed", () => {
		expect(selectMasterKeyMissing(root(blocked()))).toEqual(failure);
		const closed = connectionsReducer(
			blocked(),
			connectionDraftChanged({ scope: "s1", change: null }),
		);
		expect(selectMasterKeyMissing(root(closed))).toEqual(failure);
	});

	it("forgets it once a connection exists (the hub has a key after all) and on sign out", () => {
		const read = connectionsReducer(blocked(), connectionsLoaded([]));
		const made = connectionsReducer(read, eventsReceived([created("con_gh", "github")]));
		expect(selectMasterKeyMissing(root(made))).toBeNull();
		expect(selectMasterKeyMissing(root(connectionsReducer(blocked(), signedOut())))).toBeNull();
	});
});

describe("connections slice: the revocation question", () => {
	it("is asked per view and dropped with the question, the view or the session", () => {
		const asked = connectionsReducer(
			start(),
			connectionRevocationChanged({ scope: "s1", revocation: { id: "con_gh", kind: "github" } }),
		);
		expect(selectConnectionRevocation(root(asked), "s1")).toEqual({ id: "con_gh", kind: "github" });
		expect(selectConnectionRevocation(root(asked), "s2")).toBeNull();
		const dropped = connectionsReducer(
			asked,
			connectionRevocationChanged({ scope: "s1", revocation: null }),
		);
		expect(selectConnectionRevocation(root(dropped), "s1")).toBeNull();
		expect(
			selectConnectionRevocation(root(connectionsReducer(asked, viewScopeEnded("s1"))), "s1"),
		).toBeNull();
	});
});
