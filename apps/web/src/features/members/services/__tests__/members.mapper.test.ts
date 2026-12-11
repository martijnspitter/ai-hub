import { describe, expect, it } from "vitest";
import type { OrgMember } from "../../types/members.types";
import { toConfirmationDialog, toMemberSections } from "../members.mapper";

const person = (id: string, name: string, over: Partial<OrgMember> = {}): OrgMember => ({
	id,
	handle: name.toLowerCase(),
	displayName: name,
	email: `${name.toLowerCase()}@acme.test`,
	role: "member",
	deactivatedAt: null,
	createdAt: "2026-12-01T10:00:00Z",
	...over,
});
const anna = person("usr_anna", "Anna", { role: "admin" });
const bob = person("usr_bob", "Bob");
const cleo = person("usr_cleo", "Cleo", { role: "admin" });
const dan = person("usr_dan", "Dan", { deactivatedAt: "2026-12-10T08:00:00Z" });
const abe = person("usr_abe", "Abe", { deactivatedAt: "2026-12-09T08:00:00Z", role: "admin" });
const zoe = person("usr_zoe", "Zoe");

const names = (rows: readonly { name: string }[]) => rows.map((row) => row.name);

describe("members mapper", () => {
	it("lists active admins, then active members, each by name; the deactivated apart, by name", () => {
		const sections = toMemberSections([zoe, dan, bob, cleo, abe, anna], "usr_anna", "s1");
		expect(names(sections.active)).toEqual(["Anna", "Cleo", "Bob", "Zoe"]);
		expect(names(sections.deactivated)).toEqual(["Abe", "Dan"]);
	});

	it("marks admins and your own row, and dates the deactivation", () => {
		const { active, deactivated } = toMemberSections([anna, bob, dan], "usr_anna", "s1");
		expect(active.map((row) => [row.name, row.isAdmin, row.isYou])).toEqual([
			["Anna", true, true],
			["Bob", false, false],
		]);
		expect(deactivated[0]?.deactivated).toBe("Deactivated Dec 10, 2026");
		expect(active[0]?.deactivated).toBeNull();
		expect(active[0]?.initials).toBe("A");
	});

	it("offers Make admin and Deactivate… on a member, Make member and Deactivate… on an admin", () => {
		const { active } = toMemberSections([anna, cleo, bob], "usr_anna", "s1");
		const menu = (name: string) =>
			active.find((row) => row.name === name)?.menu.map((item) => [item.label, item.actionId]);
		expect(menu("Bob")).toEqual([
			["Make admin", "members.makeAdmin"],
			["Deactivate…", "members.askDeactivate"],
		]);
		expect(menu("Cleo")).toEqual([
			["Make member", "members.makeMember"],
			["Deactivate…", "members.askDeactivate"],
		]);
	});

	it("makes your own Make member ask first", () => {
		const { active } = toMemberSections([anna, cleo], "usr_anna", "s1");
		expect(active[0]?.menu[0]?.actionId).toBe("members.askMakeMember");
		expect(active[1]?.menu[0]?.actionId).toBe("members.makeMember");
	});

	it("offers Reactivate alone on a deactivated person", () => {
		const { deactivated } = toMemberSections([anna, dan], "usr_anna", "s1");
		expect(deactivated[0]?.menu.map((item) => [item.label, item.actionId, item.disabled])).toEqual([
			["Reactivate", "members.reactivate", false],
		]);
	});

	it("greys out the demotion and deactivation of the only active admin, as a prediction", () => {
		const only = toMemberSections([anna, bob, abe], "usr_anna", "s1").active[0];
		expect(only?.menu.map((item) => item.disabled)).toEqual([true, true]);
		const two = toMemberSections([anna, cleo, bob], "usr_anna", "s1").active[0];
		expect(two?.menu.map((item) => item.disabled)).toEqual([false, false]);
	});

	it("gives a row the values its actions need", () => {
		const { active } = toMemberSections([anna, bob], "usr_anna", "s1");
		expect(active[1]?.data).toEqual({
			scope: "s1",
			userId: "usr_bob",
			name: "Bob",
			role: "member",
			active: "true",
			self: "false",
		});
	});

	it("words the questions", () => {
		expect(toConfirmationDialog(null).title).toBe("");
		const deactivate = toConfirmationDialog({ kind: "deactivate", id: "usr_bob", name: "Bob" });
		expect(deactivate.title).toBe("Deactivate Bob?");
		expect(deactivate.description).toContain("Their messages stay");
		expect(deactivate.confirm).toBe("Deactivate");
		const demote = toConfirmationDialog({ kind: "demote", id: "usr_anna", name: "Anna" });
		expect(demote.description).toBe("You will lose access to the Hub settings.");
	});
});
