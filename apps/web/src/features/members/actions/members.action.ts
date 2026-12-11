import { defineAction } from "@/core/actions/action";
import { ChangeMemberConfirmationCommand } from "../commands/change-member-confirmation.command";
import { DeactivateUserCommand } from "../commands/deactivate-user.command";
import { ReactivateUserCommand } from "../commands/reactivate-user.command";
import { SetUserRoleCommand } from "../commands/set-user-role.command";

/**
 * The people of the org in Settings → Hub → Members (#649). Admins only: the hub decides (`admin_required`,
 * `last_admin`), the page only offers these to the ones it knows are admins.
 *
 * A selected row publishes the context `member` with `userId`, `name`, `role` (`admin` | `member`), `active`
 * (`true` | `false`), `self` (`true` | `false`) and the view's `scope`, so these are in `⌘K` and the `?` help while a
 * row is selected; each is available only where it makes sense (no Make admin for an admin).
 *
 * - `members.makeAdmin` and `members.makeMember` (`userId`) set the role. Making yourself a member asks first
 *   (`members.askMakeMember`), so `members.makeMember` is not offered for your own row; the question's Confirm runs it.
 * - `members.askDeactivate` (`scope`, `userId`, `name`) asks to confirm; `members.cancelAsk` (`scope`) drops the
 *   question; `members.deactivate` (`userId`, `confirmed`) is the confirmation: without `confirmed` it is not available, so
 *   `⌘K` on a selected row never skips the question.
 * - `members.reactivate` (`userId`) lets a deactivated person sign in again.
 */
export const membersActions = [
	defineAction({
		id: "members.makeAdmin",
		group: "preferences",
		label: "actions.members.makeAdmin",
		where: "member",
		command: ({ data }) =>
			data.userId && data.role !== "admin" && data.active !== "false"
				? SetUserRoleCommand({ id: data.userId, role: "admin" })
				: null,
	}),
	defineAction({
		id: "members.makeMember",
		group: "preferences",
		label: "actions.members.makeMember",
		where: "member",
		command: ({ data }) =>
			data.userId && data.role !== "member" && data.active !== "false" && data.self !== "true"
				? SetUserRoleCommand({ id: data.userId, role: "member" })
				: null,
	}),
	defineAction({
		id: "members.askMakeMember",
		group: "preferences",
		label: "actions.members.askMakeMember",
		where: "member",
		command: ({ data }) =>
			data.scope && data.userId && data.self === "true" && data.role === "admin"
				? ChangeMemberConfirmationCommand({
						scope: data.scope,
						confirmation: { kind: "demote", id: data.userId, name: data.name ?? "" },
					})
				: null,
	}),
	defineAction({
		id: "members.askDeactivate",
		group: "preferences",
		label: "actions.members.askDeactivate",
		where: "member",
		command: ({ data }) =>
			data.scope && data.userId && data.active !== "false"
				? ChangeMemberConfirmationCommand({
						scope: data.scope,
						confirmation: { kind: "deactivate", id: data.userId, name: data.name ?? "" },
					})
				: null,
	}),
	defineAction({
		id: "members.cancelAsk",
		group: "preferences",
		label: "actions.members.cancelAsk",
		where: "global",
		command: ({ data }) =>
			data.scope
				? ChangeMemberConfirmationCommand({ scope: data.scope, confirmation: null })
				: null,
	}),
	defineAction({
		id: "members.deactivate",
		group: "preferences",
		label: "actions.members.deactivate",
		where: "global",
		command: ({ data }) =>
			data.userId && data.confirmed === "true" ? DeactivateUserCommand({ id: data.userId }) : null,
	}),
	defineAction({
		id: "members.reactivate",
		group: "preferences",
		label: "actions.members.reactivate",
		where: "member",
		command: ({ data }) =>
			data.userId && data.active !== "true" ? ReactivateUserCommand({ id: data.userId }) : null,
	}),
];
