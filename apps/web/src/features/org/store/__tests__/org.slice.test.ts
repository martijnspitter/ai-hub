import { describe, expect, it } from "vitest";
import { eventsReceived, type HubEvent } from "@/core/store/events";
import { signedOut } from "@/core/store/session";
import { viewScopeEnded } from "@/core/store/view-scope";
import type { OrgSettings } from "../../types/org.types";
import {
	orgDraftChanged,
	orgNameLoaded,
	orgReducer,
	orgSettingsLoaded,
	selectOrgDraft,
	selectOrgName,
	selectOrgSettings,
	selectOrgStale,
} from "../org.slice";

const anna = { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" } as const;
const settings: OrgSettings = {
	name: "Acme",
	nameSource: "database",
	domains: ["acme.test"],
	emails: [],
	allowListSource: "database",
	unmatchedPeople: 0,
	version: 2,
};

function event(type: string, payload: Record<string, unknown>): HubEvent {
	return {
		seq: 1,
		id: "evt_1",
		type,
		occurred_at: "2026-12-20T10:05:00Z",
		actor: anna,
		subject: "org",
		payload,
	};
}

const state = (...actions: Parameters<typeof orgReducer>[1][]) =>
	actions.reduce(orgReducer, orgReducer(undefined, { type: "@@init" }));
const root = (org: ReturnType<typeof state>) => ({ org });

describe("org slice", () => {
	it("holds nothing before it is read", () => {
		const s = root(state());
		expect(selectOrgName(s)).toBeNull();
		expect(selectOrgSettings(s)).toBeNull();
		expect(selectOrgStale(s)).toBe(false);
	});

	it("keeps the name it read, and the settings, whose name is the Org's name", () => {
		expect(selectOrgName(root(state(orgNameLoaded("Acme"))))).toBe("Acme");
		const s = root(state(orgNameLoaded(""), orgSettingsLoaded(settings)));
		expect(selectOrgName(s)).toBe("Acme");
		expect(selectOrgSettings(s)).toEqual(settings);
	});

	it("takes a new name from org.named, in the name and in the settings it holds", () => {
		const s = root(
			state(
				orgSettingsLoaded(settings),
				eventsReceived([event("org.named", { name: "Acme Inc" })]),
			),
		);

		expect(selectOrgName(s)).toBe("Acme Inc");
		expect(selectOrgSettings(s)).toMatchObject({
			name: "Acme Inc",
			nameSource: "database",
			version: 3,
		});
	});

	it("names the Org for everyone, with no settings read", () => {
		const s = root(state(eventsReceived([event("org.named", { name: "Acme" })])));

		expect(selectOrgName(s)).toBe("Acme");
		expect(selectOrgSettings(s)).toBeNull();
	});

	it("takes the lists of org.allow_list_changed, and says who no longer matches is to be read again", () => {
		const s = root(
			state(
				orgSettingsLoaded(settings),
				eventsReceived([
					event("org.allow_list_changed", {
						domains: ["b.test", "a.test"],
						emails: null,
						before_domains: ["acme.test"],
						before_emails: null,
					}),
				]),
			),
		);

		expect(selectOrgSettings(s)).toMatchObject({
			domains: ["a.test", "b.test"],
			emails: [],
			allowListSource: "database",
			version: 3,
		});
		expect(selectOrgStale(s)).toBe(true);
		expect(selectOrgStale(root(state(orgSettingsLoaded(settings))))).toBe(false);
	});

	it("is not stale any more once the settings were read again", () => {
		const s = root(
			state(
				orgSettingsLoaded(settings),
				eventsReceived([
					event("org.allow_list_changed", {
						domains: [],
						emails: [],
						before_domains: [],
						before_emails: [],
					}),
				]),
				orgSettingsLoaded({ ...settings, domains: [], allowListSource: "default", version: 3 }),
			),
		);

		expect(selectOrgStale(s)).toBe(false);
		expect(selectOrgSettings(s)?.allowListSource).toBe("default");
	});

	it("doesn't take a list from the database while the environment sets it", () => {
		const locked = { ...settings, allowListSource: "env" as const };
		const s = root(
			state(
				orgSettingsLoaded(locked),
				eventsReceived([
					event("org.allow_list_changed", {
						domains: ["x.test"],
						emails: [],
						before_domains: [],
						before_emails: [],
					}),
				]),
			),
		);

		expect(selectOrgSettings(s)).toMatchObject({ domains: ["acme.test"], allowListSource: "env" });
	});

	it("keeps a form's draft by scope, merging what is typed; typing answers the last refusal", () => {
		const failure = { code: "allow_list_empty", title: "Empty", hint: "Keep one." };
		let s = state(
			orgDraftChanged({ scope: "a", change: { name: "Acme Inc" } }),
			orgDraftChanged({ scope: "a", change: { failure } }),
		);
		expect(selectOrgDraft(root(s), "a")).toEqual({
			name: "Acme Inc",
			domainInput: "",
			emailInput: "",
			failure,
		});

		s = orgReducer(s, orgDraftChanged({ scope: "a", change: { domainInput: "x" } }));
		expect(selectOrgDraft(root(s), "a")).toMatchObject({
			name: "Acme Inc",
			domainInput: "x",
			failure: null,
		});
		expect(selectOrgDraft(root(s), "b")).toBeNull();
	});

	it("drops a draft when it is closed or its view ends, and everything on sign-out", () => {
		const typed = orgDraftChanged({ scope: "a", change: { name: "x" } });
		expect(
			selectOrgDraft(root(state(typed, orgDraftChanged({ scope: "a", change: null }))), "a"),
		).toBeNull();
		expect(selectOrgDraft(root(state(typed, viewScopeEnded("a"))), "a")).toBeNull();
		expect(selectOrgName(root(state(orgNameLoaded("Acme"), signedOut())))).toBeNull();
	});
});
