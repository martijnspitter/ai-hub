import { describe, expect, it } from "vitest";
import type { OrgDraft, OrgSettings } from "../../types/org.types";
import {
	addedChange,
	canSave,
	orgChange,
	pendingChange,
	removedChange,
	toOrgFailure,
	toOrgForm,
	toOrgSaveContext,
	withAdded,
} from "../org.mapper";

const settings: OrgSettings = {
	name: "Acme",
	nameSource: "database",
	domains: ["acme.test"],
	emails: ["carol@partner.test"],
	allowListSource: "database",
	unmatchedPeople: 0,
	version: 2,
};
const envLocked: OrgSettings = { ...settings, allowListSource: "env" };
const unnamed: OrgSettings = { ...settings, name: "", nameSource: "default", version: 0 };

const draft = (over: Partial<OrgDraft> = {}): OrgDraft => ({
	domainInput: "",
	emailInput: "",
	failure: null,
	...over,
});

describe("toOrgForm", () => {
	it("shows the settings, each with its source", () => {
		const form = toOrgForm(settings, null, false);

		expect(form.name).toMatchObject({ value: "Acme", maxLength: 60, problem: null });
		expect(form.name.source).toEqual({ source: "database", label: "Set here" });
		expect(form.domains.chips.map((chip) => chip.value)).toEqual(["acme.test"]);
		expect(form.domains.chips[0]?.removeLabel).toBe("Remove the domain acme.test");
		expect(form.emails.chips.map((chip) => chip.value)).toEqual(["carol@partner.test"]);
		expect(form.domains.source.source).toBe("database");
		expect(form.canSave).toBe(false);
	});

	it("says an unnamed Org is not set", () => {
		expect(toOrgForm(unnamed, null, false).name.source).toEqual({
			source: "default",
			label: "Not set",
		});
	});

	it("makes a list the environment sets read-only, with the way to change it", () => {
		const form = toOrgForm(envLocked, null, false);

		expect(form.domains).toMatchObject({ locked: true, canAdd: false });
		expect(form.emails.locked).toBe(true);
		expect(form.domains.source).toEqual({
			source: "env",
			label: "Set by the server's environment",
		});
		expect(form.domains.lockedNote).toMatch(/HUB_ALLOWED_DOMAINS/);
		expect(toOrgForm(settings, null, false).domains.lockedNote).toBeNull();
	});

	it("keeps the name editable while the lists are locked, and changes nothing else", () => {
		const typed = draft({ name: "Acme Inc", domains: ["other.test"] });

		expect(orgChange(envLocked, typed)).toEqual({ name: "Acme Inc" });
		expect(canSave(envLocked, typed)).toBe(true);
		expect(toOrgForm(envLocked, typed, false).domains.chips.map((c) => c.value)).toEqual([
			"acme.test",
		]);
	});

	it("counts the people who no longer match, with the link to the members", () => {
		expect(toOrgForm(settings, null, false).unmatched).toBeNull();
		expect(toOrgForm({ ...settings, unmatchedPeople: 1 }, null, false).unmatched).toEqual({
			text: "1 active person no longer matches the list.",
			linkLabel: "Open the members",
			href: "/settings/members",
		});
		expect(toOrgForm({ ...settings, unmatchedPeople: 3 }, null, false).unmatched?.text).toBe(
			"3 active people no longer match the list.",
		);
	});

	it("says nothing limits who may join while both lists are empty", () => {
		expect(toOrgForm(settings, null, false).openNotice).toBeNull();
		expect(
			toOrgForm({ ...settings, domains: [], emails: [], allowListSource: "default" }, null, false)
				.openNotice,
		).toMatch(/Nothing limits who may join/);
	});

	it("shows what was typed over the settings, and when saving", () => {
		const form = toOrgForm(settings, draft({ name: "Acme Inc", domainInput: "new.test" }), true);

		expect(form.name.value).toBe("Acme Inc");
		expect(form.domains.input).toBe("new.test");
		expect(form.domains.canAdd).toBe(true);
		expect(form.saving).toBe(true);
		expect(form.canSave).toBe(false);
	});

	it("shows the hub's last refusal with its hint", () => {
		const failure = toOrgFailure("allow_list_empty", "Empty", "Keep at least one.");

		expect(toOrgForm(settings, draft({ failure }), false).failure).toEqual({
			message: "The list can't be empty: anyone with a Google account could join.",
			hint: "Keep at least one.",
		});
		expect(toOrgForm(settings, draft(), false).failure).toBeNull();
	});
});

describe("validation", () => {
	it("refuses a name that is emptied, and one that is too long; an unnamed Org may stay unnamed", () => {
		expect(toOrgForm(settings, draft({ name: "  " }), false).name.problem).toBe(
			"A name needs at least one character.",
		);
		expect(toOrgForm(settings, draft({ name: "x".repeat(61) }), false).name.problem).toBe(
			"A name is at most 60 characters.",
		);
		expect(toOrgForm(unnamed, draft({ name: "" }), false).name.problem).toBeNull();
		expect(canSave(settings, draft({ name: "" }))).toBe(false);
		expect(canSave(settings, draft({ name: "x".repeat(61) }))).toBe(false);
	});

	it("refuses a value that is not a domain or an address, before it becomes a chip", () => {
		const form = toOrgForm(settings, draft({ domainInput: "a@b.test", emailInput: "nope" }), false);

		expect(form.domains.inputProblem).toBe("Use a domain such as acme.test, without the @.");
		expect(form.domains.canAdd).toBe(false);
		expect(form.emails.inputProblem).toBe("Use an address such as carol@partner.test.");
		expect(canSave(settings, draft({ name: "Acme Inc", emailInput: "nope" }))).toBe(false);
	});

	it("accepts a domain typed with an @ and capitals, as the hub keeps it", () => {
		expect(withAdded(["acme.test"], "domains", "@Other.TEST")).toEqual(["acme.test", "other.test"]);
		expect(withAdded([], "emails", " Dan@Partner.test ")).toEqual(["dan@partner.test"]);
	});

	it("adds nothing twice, and nothing that is empty or invalid", () => {
		expect(withAdded(["acme.test"], "domains", "ACME.test")).toEqual(["acme.test"]);
		expect(withAdded(["acme.test"], "domains", "  ")).toEqual(["acme.test"]);
		expect(withAdded(["acme.test"], "domains", "nodot")).toEqual(["acme.test"]);
	});
});

describe("what a save changes", () => {
	it("is nothing while the draft says what the settings say", () => {
		expect(orgChange(settings, null)).toEqual({});
		expect(orgChange(settings, draft({ name: "Acme", domains: ["acme.test"] }))).toEqual({});
		expect(canSave(settings, draft({ name: " Acme " }))).toBe(false);
	});

	it("sends only the fields that differ, a list as a whole, sorted", () => {
		expect(orgChange(settings, draft({ name: " Acme Inc " }))).toEqual({ name: "Acme Inc" });
		expect(orgChange(settings, draft({ domains: ["z.test", "acme.test", "b.test"] }))).toEqual({
			domains: ["acme.test", "b.test", "z.test"],
		});
		expect(orgChange(settings, draft({ emails: [] }))).toEqual({ emails: [] });
	});

	it("adds what is typed into a field, if it is valid", () => {
		expect(orgChange(settings, draft({ domainInput: "new.test" }))).toEqual({
			domains: ["acme.test", "new.test"],
		});
		expect(pendingChange(settings, draft({ domainInput: "new.test", emailInput: "bad" }))).toEqual({
			domains: ["acme.test", "new.test"],
			emails: ["carol@partner.test"],
			domainInput: "",
			emailInput: "bad",
		});
		expect(pendingChange(settings, draft({ name: "x" }))).toBeNull();
	});

	it("builds the draft changes of an added and a removed chip", () => {
		expect(addedChange(settings, draft({ emailInput: "dan@partner.test" }), "emails")).toEqual({
			emails: ["carol@partner.test", "dan@partner.test"],
			emailInput: "",
		});
		expect(removedChange(settings, null, "domains", "acme.test")).toEqual({ domains: [] });
		expect(
			removedChange(settings, draft({ emails: ["a@b.test", "c@d.test"] }), "emails", "a@b.test"),
		).toEqual({
			emails: ["c@d.test"],
		});
	});

	it("is the action context: the version, and only what changes; a list one value per line", () => {
		expect(toOrgSaveContext({ name: "Acme Inc" }, settings)).toEqual({
			version: "2",
			name: "Acme Inc",
		});
		expect(toOrgSaveContext({ domains: ["a.test", "b.test"], emails: [] }, settings)).toEqual({
			version: "2",
			domains: "a.test\nb.test",
			emails: "",
		});
	});
});

describe("toOrgFailure", () => {
	it("says the known refusals in our words and keeps the hub's hint", () => {
		expect(toOrgFailure("allow_list_locks_you_out", "t", "Add your email first.")).toEqual({
			code: "allow_list_locks_you_out",
			title: "This list would no longer admit your own email, so you couldn't sign in again.",
			hint: "Add your email first.",
		});
		expect(
			toOrgFailure("org_setting_env_locked", "t", "Change HUB_ALLOWED_DOMAINS."),
		).toMatchObject({
			title: "The server's environment sets the allow-list, so it can't be changed here.",
			hint: "Change HUB_ALLOWED_DOMAINS.",
		});
	});

	it("says a stale version was read again, without the hub's hint", () => {
		expect(toOrgFailure("org_version_mismatch", "t", "Read them again.")).toMatchObject({
			title: expect.stringMatching(/read again/),
			hint: "",
		});
	});

	it("keeps the hub's title for a refusal it doesn't know", () => {
		expect(toOrgFailure("hub_unreachable", "Hub is down", undefined)).toEqual({
			code: "hub_unreachable",
			title: "Hub is down",
			hint: "",
		});
	});
});
