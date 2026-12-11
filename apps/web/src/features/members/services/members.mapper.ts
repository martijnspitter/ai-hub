import { translate } from "@/core/i18n/translate";
import { initialsOf, unitOf } from "@/shared/lib/author-mark";
import type {
	MemberConfirmation,
	MemberMenuItemViewModel,
	MemberRowViewModel,
	MemberSectionsViewModel,
	OrgMember,
} from "../types/members.types";

const dayFormat = new Intl.DateTimeFormat("en-US", {
	year: "numeric",
	month: "short",
	day: "numeric",
	timeZone: "UTC",
});

const byName = (a: OrgMember, b: OrgMember) =>
	a.displayName.localeCompare(b.displayName) || a.handle.localeCompare(b.handle);

function menuOf(
	member: OrgMember,
	isYou: boolean,
	onlyActiveAdmin: boolean,
): MemberMenuItemViewModel[] {
	if (member.deactivatedAt !== null) {
		return [
			{
				id: "reactivate",
				label: translate("members.menu.reactivate"),
				actionId: "members.reactivate",
				tone: "default",
				disabled: false,
			},
		];
	}
	// The hub keeps one active admin (409 `last_admin`); the item is greyed out as a prediction, the hub still decides.
	const protectedAdmin = member.role === "admin" && onlyActiveAdmin;
	return [
		member.role === "admin"
			? {
					id: "makeMember",
					label: translate("members.menu.makeMember"),
					actionId: isYou ? "members.askMakeMember" : "members.makeMember",
					tone: "default",
					disabled: protectedAdmin,
				}
			: {
					id: "makeAdmin",
					label: translate("members.menu.makeAdmin"),
					actionId: "members.makeAdmin",
					tone: "default",
					disabled: false,
				},
		{
			id: "deactivate",
			label: translate("members.menu.deactivate"),
			actionId: "members.askDeactivate",
			tone: "danger",
			disabled: protectedAdmin,
		},
	];
}

/**
 * The people as rows: active ones first (admins, then members, each by name), then the deactivated in their own
 * section. `meId` marks your own row (You).
 */
export function toMemberSections(
	members: readonly OrgMember[],
	meId: string | null,
	scope: string,
): MemberSectionsViewModel {
	const active = members.filter((member) => member.deactivatedAt === null);
	const activeAdmins = active.filter((member) => member.role === "admin").length;
	const toRow = (member: OrgMember): MemberRowViewModel => {
		const isYou = member.id === meId;
		return {
			id: member.id,
			name: member.displayName,
			handle: translate("members.handle", { handle: member.handle }),
			email: member.email,
			initials: initialsOf(member.displayName),
			unit: unitOf(member.id),
			isAdmin: member.role === "admin",
			isYou,
			deactivated: member.deactivatedAt
				? translate("members.deactivatedOn", {
						when: dayFormat.format(new Date(member.deactivatedAt)),
					})
				: null,
			deactivatedAt: member.deactivatedAt,
			menuLabel: translate("members.menu", { name: member.displayName }),
			menu: menuOf(member, isYou, activeAdmins === 1),
			data: {
				scope,
				userId: member.id,
				name: member.displayName,
				role: member.role,
				active: member.deactivatedAt === null ? "true" : "false",
				self: isYou ? "true" : "false",
			},
		};
	};
	return {
		active: [
			...active.filter((member) => member.role === "admin").sort(byName),
			...active.filter((member) => member.role !== "admin").sort(byName),
		].map(toRow),
		deactivated: members
			.filter((member) => member.deactivatedAt !== null)
			.sort(byName)
			.map(toRow),
	};
}

/** What the dialog says while an admin confirms; empty while nothing is asked. */
export function toConfirmationDialog(confirmation: MemberConfirmation | null): {
	title: string;
	description: string;
	confirm: string;
} {
	if (!confirmation) {
		return { title: "", description: "", confirm: "" };
	}
	return confirmation.kind === "deactivate"
		? {
				title: translate("members.deactivate.title", { name: confirmation.name }),
				description: translate("members.deactivate.body"),
				confirm: translate("members.deactivate.confirm"),
			}
		: {
				title: translate("members.demote.title"),
				description: translate("members.demote.body"),
				confirm: translate("members.demote.confirm"),
			};
}
