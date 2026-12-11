import { describe, expect, it } from "vitest";
import { contextOf, emptyActionContext } from "@/core/actions/action";
import { ChangeMemberConfirmationCommand } from "../../commands/change-member-confirmation.command";
import { DeactivateUserCommand } from "../../commands/deactivate-user.command";
import { ReactivateUserCommand } from "../../commands/reactivate-user.command";
import { SetUserRoleCommand } from "../../commands/set-user-role.command";
import { membersActions } from "../members.action";

const byId = (id: string) => membersActions.find((action) => action.id === id);
const row = (over: Record<string, string> = {}) =>
	contextOf({
		scope: "s1",
		userId: "usr_bob",
		name: "Bob",
		role: "member",
		active: "true",
		self: "false",
		...over,
	});

describe("members actions", () => {
	it("makes a member an admin, and an admin a member, never the role they have", () => {
		expect(byId("members.makeAdmin")?.command(row())).toEqual(
			SetUserRoleCommand({ id: "usr_bob", role: "admin" }),
		);
		expect(byId("members.makeAdmin")?.command(row({ role: "admin" }))).toBeNull();
		expect(byId("members.makeMember")?.command(row({ role: "admin" }))).toEqual(
			SetUserRoleCommand({ id: "usr_bob", role: "member" }),
		);
		expect(byId("members.makeMember")?.command(row())).toBeNull();
		expect(byId("members.makeAdmin")?.command(emptyActionContext)).toBeNull();
	});

	it("offers no role change for a deactivated person", () => {
		expect(byId("members.makeAdmin")?.command(row({ active: "false" }))).toBeNull();
		expect(byId("members.makeMember")?.command(row({ role: "admin", active: "false" }))).toBeNull();
	});

	it("asks before you make yourself a member: the plain action is not there for your own row", () => {
		const own = row({ role: "admin", self: "true", userId: "usr_anna", name: "Anna" });
		expect(byId("members.makeMember")?.command(own)).toBeNull();
		expect(byId("members.askMakeMember")?.command(own)).toEqual(
			ChangeMemberConfirmationCommand({
				scope: "s1",
				confirmation: { kind: "demote", id: "usr_anna", name: "Anna" },
			}),
		);
		expect(byId("members.askMakeMember")?.command(row({ role: "admin" }))).toBeNull();
		// The question's Confirm runs it with the user id alone.
		expect(byId("members.makeMember")?.command(contextOf({ userId: "usr_anna" }))).toEqual(
			SetUserRoleCommand({ id: "usr_anna", role: "member" }),
		);
	});

	it("asks before deactivating, and deactivating needs the confirmation's flag", () => {
		expect(byId("members.askDeactivate")?.command(row())).toEqual(
			ChangeMemberConfirmationCommand({
				scope: "s1",
				confirmation: { kind: "deactivate", id: "usr_bob", name: "Bob" },
			}),
		);
		expect(byId("members.askDeactivate")?.command(row({ active: "false" }))).toBeNull();
		expect(byId("members.deactivate")?.command(row())).toBeNull();
		expect(byId("members.deactivate")?.command(contextOf({ userId: "usr_bob" }))).toBeNull();
		expect(
			byId("members.deactivate")?.command(contextOf({ userId: "usr_bob", confirmed: "true" })),
		).toEqual(DeactivateUserCommand({ id: "usr_bob" }));
	});

	it("drops the question, and reactivates a deactivated person only", () => {
		expect(byId("members.cancelAsk")?.command(contextOf({ scope: "s1" }))).toEqual(
			ChangeMemberConfirmationCommand({ scope: "s1", confirmation: null }),
		);
		expect(byId("members.reactivate")?.command(row({ active: "false" }))).toEqual(
			ReactivateUserCommand({ id: "usr_bob" }),
		);
		expect(byId("members.reactivate")?.command(row())).toBeNull();
	});

	it("applies while a person is selected, except the question's own", () => {
		for (const id of [
			"members.makeAdmin",
			"members.makeMember",
			"members.askMakeMember",
			"members.askDeactivate",
			"members.reactivate",
		]) {
			expect(byId(id)?.where).toBe("member");
		}
	});
});
