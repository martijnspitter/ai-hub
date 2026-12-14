import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { HubExtension } from "../../types/hub-commands.types";
import {
	hubCommandPeopleLoaded,
	hubCommandsReducer,
	hubExtensionsLoaded,
	selectHubCommandPeople,
	selectHubExtensions,
	selectWithdrawal,
	withdrawalChanged,
} from "../hub-commands.slice";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;

function event(seq: number, type: string, payload: object): HubEvent {
	return {
		seq,
		id: `evt_${seq}`,
		type,
		occurred_at: "2026-12-15T09:00:00Z",
		actor: anna,
		subject: "org",
		payload,
	} as HubEvent;
}

const off = (seq: number, extension_id: string, command_id: string) =>
	event(seq, "command.turned_off", { extension_id, command_id });
const on = (seq: number, extension_id: string, command_id: string) =>
	event(seq, "command.turned_on", { extension_id, command_id });
const withdrawn = (seq: number, extension_id: string, version: string) =>
	event(seq, "extension.withdrawn", { extension_id, version });
const offered = (seq: number, extension_id: string, version: string) =>
	event(seq, "extension.offered", { extension_id, name: "On-call", version });

const defaults: HubExtension = {
	id: "hub",
	name: "Hub",
	version: "1.2.0",
	isDefault: true,
	offeredBy: null,
	offeredAt: null,
	commands: [
		{ id: "standup", title: "Write my standup", description: "", prompt: "p", enabled: true },
		{ id: "gate", title: "Is this needed?", description: "", prompt: "p", enabled: true },
	],
};
const oncall: HubExtension = {
	id: "acme-oncall",
	name: "On-call",
	version: "1.2.0",
	isDefault: false,
	offeredBy: "usr_anna",
	offeredAt: "2026-12-15T09:00:00Z",
	commands: [
		{ id: "handover", title: "Write the handover", description: "", prompt: "p", enabled: true },
	],
};

const init = hubCommandsReducer(undefined, { type: "@@init" });
const root = (hubCommands: typeof init) => ({ hubCommands });
const switches = (s: typeof init) =>
	(selectHubExtensions(root(s)) ?? []).flatMap((e) =>
		e.commands.map((c) => `${e.id}/${c.id}:${c.enabled ? "on" : "off"}`),
	);

describe("the hub's extensions, for admins (#738)", () => {
	it("is null before the read and seeded by list_hub_extensions", () => {
		expect(selectHubExtensions(root(init))).toBeNull();
		const s = hubCommandsReducer(init, hubExtensionsLoaded([defaults, oncall]));
		expect(switches(s)).toEqual(["hub/standup:on", "hub/gate:on", "acme-oncall/handover:on"]);
	});

	it("turns a command off and on again as the events say", () => {
		const loaded = hubCommandsReducer(init, hubExtensionsLoaded([defaults, oncall]));
		const turnedOff = hubCommandsReducer(loaded, eventsReceived([off(1, "hub", "standup")]));
		expect(switches(turnedOff)).toEqual([
			"hub/standup:off",
			"hub/gate:on",
			"acme-oncall/handover:on",
		]);
		const turnedOn = hubCommandsReducer(turnedOff, eventsReceived([on(2, "hub", "standup")]));
		expect(switches(turnedOn)).toEqual(switches(loaded));
	});

	it("doesn't let a read that an event overtook turn a switch back", () => {
		const s = hubCommandsReducer(
			hubCommandsReducer(init, eventsReceived([off(1, "hub", "standup")])),
			hubExtensionsLoaded([defaults]),
		);
		expect(switches(s)).toEqual(["hub/standup:off", "hub/gate:on"]);
	});

	it("drops a withdrawn extension, and an older read doesn't bring it back", () => {
		const loaded = hubCommandsReducer(init, hubExtensionsLoaded([defaults, oncall]));
		const s = hubCommandsReducer(loaded, eventsReceived([withdrawn(1, "acme-oncall", "1.2.0")]));
		expect(selectHubExtensions(root(s))?.map((e) => e.id)).toEqual(["hub"]);
		const reread = hubCommandsReducer(s, hubExtensionsLoaded([defaults, oncall]));
		expect(selectHubExtensions(root(reread))?.map((e) => e.id)).toEqual(["hub"]);
	});

	it("forgets a withdrawn extension's switches: offered again, its commands are on", () => {
		const s = hubCommandsReducer(
			init,
			eventsReceived([
				off(1, "acme-oncall", "handover"),
				withdrawn(2, "acme-oncall", "1.2.0"),
				offered(3, "acme-oncall", "1.3.0"),
			]),
		);
		const reread = hubCommandsReducer(s, hubExtensionsLoaded([{ ...oncall, version: "1.3.0" }]));
		expect(switches(reread)).toEqual(["acme-oncall/handover:on"]);
	});

	it("reads again after an offer, and learns who offered it", () => {
		const loaded = hubCommandsReducer(init, hubExtensionsLoaded([defaults]));
		const s = hubCommandsReducer(loaded, eventsReceived([offered(1, "acme-oncall", "1.2.0")]));
		expect(s.stale).toBe(true);
		expect(selectHubCommandPeople(root(s))).toEqual({ usr_anna: "Anna" });
		expect(hubCommandsReducer(s, hubExtensionsLoaded([defaults, oncall])).stale).toBe(false);
	});

	it("keeps the names read, and follows a rename", () => {
		const s = hubCommandsReducer(
			hubCommandsReducer(init, hubCommandPeopleLoaded([{ id: "usr_anna", name: "Anna" }])),
			eventsReceived([
				event(1, "user.profile_updated", { user_id: "usr_anna", display_name: "Anna B." }),
			]),
		);
		expect(selectHubCommandPeople(root(s))).toEqual({ usr_anna: "Anna B." });
	});

	it("keeps a withdrawal question per view scope, and forgets it with the view and on sign-out", () => {
		const asked = hubCommandsReducer(
			init,
			withdrawalChanged({
				scope: "s1",
				withdrawal: { extensionId: "acme-oncall", name: "On-call" },
			}),
		);
		expect(selectWithdrawal(root(asked), "s1")).toEqual({
			extensionId: "acme-oncall",
			name: "On-call",
		});
		expect(
			selectWithdrawal(root(hubCommandsReducer(asked, viewScopeEnded("s1"))), "s1"),
		).toBeNull();
		expect(
			selectWithdrawal(
				root(hubCommandsReducer(asked, withdrawalChanged({ scope: "s1", withdrawal: null }))),
				"s1",
			),
		).toBeNull();
		expect(hubCommandsReducer(asked, signedOut())).toEqual(init);
	});
});
