import type { components } from "@/shared/api/schema.gen";

export type MemberRole = components["schemas"]["User"]["role"];

/** A person of the org as Settings → Hub → Members knows them (`list_users`, `user.*` events). */
export interface OrgMember {
	readonly id: string;
	readonly handle: string;
	readonly displayName: string;
	readonly email: string;
	readonly role: MemberRole;
	/** When an admin deactivated them; null while they are active. */
	readonly deactivatedAt: string | null;
	readonly createdAt: string;
}

/** What an admin is asked to confirm before it happens: deactivating someone, or making themselves a member. */
export interface MemberConfirmation {
	readonly kind: "deactivate" | "demote";
	readonly id: string;
	readonly name: string;
}

/** One entry of a row's menu: it runs the action `actionId` with `data` (and `scope`, which the view adds). */
export interface MemberMenuItemViewModel {
	readonly id: "makeAdmin" | "makeMember" | "deactivate" | "reactivate";
	readonly label: string;
	readonly actionId: string;
	readonly tone: "default" | "danger";
	readonly disabled: boolean;
}

export interface MemberRowViewModel {
	readonly id: string;
	readonly name: string;
	readonly handle: string;
	readonly email: string;
	readonly initials: string;
	readonly unit: string;
	readonly isAdmin: boolean;
	readonly isYou: boolean;
	/** "Deactivated Dec 10, 2026", or null for an active person. */
	readonly deactivated: string | null;
	readonly deactivatedAt: string | null;
	readonly menuLabel: string;
	readonly menu: readonly MemberMenuItemViewModel[];
	/** What the row's actions need, as the selection publishes it and the menu passes it. */
	readonly data: Readonly<Record<string, string>>;
}

export interface MemberSectionsViewModel {
	readonly active: readonly MemberRowViewModel[];
	readonly deactivated: readonly MemberRowViewModel[];
}
