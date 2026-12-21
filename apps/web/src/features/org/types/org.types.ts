/** Where a setting's value comes from (`SettingSource`): the server's environment, an admin, or nobody. */
export type OrgSettingSource = "env" | "database" | "default";

/** The Org's settings as they are in effect (`get_org_settings`, ADR-0035). */
export interface OrgSettings {
	readonly name: string;
	readonly nameSource: OrgSettingSource;
	/** The effective allowed email domains (the environment's while `allowListSource` is `env`), sorted. */
	readonly domains: string[];
	/** The effective allowed email addresses, sorted. */
	readonly emails: string[];
	readonly allowListSource: OrgSettingSource;
	/** How many active people the effective list no longer admits. */
	readonly unmatchedPeople: number;
	/** Of the stored settings: the `If-Match` of `set_org`. */
	readonly version: number;
}

/** The two lists of the allow-list. */
export type OrgListId = "domains" | "emails";

/** The hub's last refusal of a save, as the form shows it. */
export interface OrgFailure {
	readonly code: string;
	readonly title: string;
	readonly hint: string;
}

/** What an admin typed into the form of a view and has not saved: only what differs from the settings is a change. */
export interface OrgDraft {
	readonly name?: string;
	readonly domains?: string[];
	readonly emails?: string[];
	/** What is typed into a list's field and not yet added as a chip. */
	readonly domainInput: string;
	readonly emailInput: string;
	readonly failure: OrgFailure | null;
}

/** A change to a draft: the fields given replace the draft's; `failure` is the hub's last answer (`null` clears it). */
export interface OrgDraftChange {
	readonly name?: string;
	readonly domains?: string[];
	readonly emails?: string[];
	readonly domainInput?: string;
	readonly emailInput?: string;
	readonly failure?: OrgFailure | null;
}

/** What `set_org` is asked to change: absent fields stay as they are, a list replaces the list. */
export interface OrgChange {
	readonly name?: string;
	readonly domains?: string[];
	readonly emails?: string[];
}

/** A source of a setting, as the form says it. */
export interface OrgSourceViewModel {
	readonly source: OrgSettingSource;
	readonly label: string;
}

/** One chip of a list. */
interface OrgChipViewModel {
	readonly value: string;
	readonly removeLabel: string;
}

/** One of the two lists, ready to draw. */
export interface OrgListViewModel {
	readonly id: OrgListId;
	readonly label: string;
	readonly hint: string;
	readonly chips: readonly OrgChipViewModel[];
	readonly emptyText: string;
	readonly input: string;
	readonly inputLabel: string;
	readonly placeholder: string;
	readonly addLabel: string;
	readonly inputProblem: string | null;
	readonly canAdd: boolean;
	readonly source: OrgSourceViewModel;
	/** The environment sets the list: read-only here, with `lockedNote` saying how to change it. */
	readonly locked: boolean;
	readonly lockedNote: string | null;
}

/** The form of Settings → Hub → Org, ready to draw. */
export interface OrgFormViewModel {
	readonly name: {
		readonly value: string;
		readonly maxLength: number;
		readonly source: OrgSourceViewModel;
		readonly problem: string | null;
	};
	readonly domains: OrgListViewModel;
	readonly emails: OrgListViewModel;
	/** Both lists are empty: nothing limits who may join. */
	readonly openNotice: string | null;
	/** "N people no longer match the list", with the link to the people. */
	readonly unmatched: {
		readonly text: string;
		readonly linkLabel: string;
		readonly href: string;
	} | null;
	/** What the hub refused the last save with. */
	readonly failure: { readonly message: string; readonly hint: string | null } | null;
	readonly canSave: boolean;
	readonly saving: boolean;
}

export const orgNameMaxLength = 60;
