import { type TranslationKey, translate } from "@/core/i18n/translate";
import { paths } from "@/shared/lib/paths";
import {
	type SettingsNavGroupViewModel,
	type SettingsSectionId,
	settingsSectionIds,
} from "../types/settings.types";

interface SectionDefinition {
	readonly id: SettingsSectionId;
	readonly label: TranslationKey;
	/** Only for admins: the hub decides who is one (`me.user.role`), the client only hides what isn't theirs. */
	readonly adminOnly: boolean;
}

interface GroupDefinition {
	readonly id: string;
	readonly title: TranslationKey;
	readonly sections: readonly SectionDefinition[];
}

const groups: readonly GroupDefinition[] = [
	{
		id: "account",
		title: "settings.group.account",
		sections: [
			{ id: "profile", label: "settings.section.profile", adminOnly: false },
			{ id: "appearance", label: "settings.section.appearance", adminOnly: false },
			{ id: "notifications", label: "settings.section.notifications", adminOnly: false },
		],
	},
	{
		id: "agent",
		title: "settings.group.agent",
		sections: [{ id: "agent", label: "settings.section.agent", adminOnly: false }],
	},
	{
		id: "hub",
		title: "settings.group.hub",
		// Everyone reads the org's repos and the hub's commands (admins change them); the rest of the Hub group is for admins.
		sections: [
			{ id: "repos", label: "settings.section.repos", adminOnly: false },
			{ id: "commands", label: "settings.section.commands", adminOnly: false },
			{ id: "org", label: "settings.section.org", adminOnly: true },
			{ id: "members", label: "settings.section.members", adminOnly: true },
			{ id: "connections", label: "settings.section.connections", adminOnly: true },
			{ id: "about", label: "settings.section.about", adminOnly: true },
			{ id: "audit", label: "settings.section.audit", adminOnly: true },
		],
	},
];

const adminOnlySections: ReadonlySet<SettingsSectionId> = new Set(
	groups.flatMap((group) => group.sections.filter((s) => s.adminOnly).map((s) => s.id)),
);

/** Whether `id` names a section of Settings. */
export function isSettingsSection(id: string): id is SettingsSectionId {
	return (settingsSectionIds as readonly string[]).includes(id);
}

/** Whether a person with this role may see the section's contents. */
export function sectionAllowed(id: SettingsSectionId, isAdmin: boolean): boolean {
	return isAdmin || !adminOnlySections.has(id);
}

/** The settings sidebar: groups of sections, without the sections (and the groups left empty) a member may not see. */
export function toSettingsNav(isAdmin: boolean): SettingsNavGroupViewModel[] {
	return groups
		.map((group) => ({
			id: group.id,
			title: translate(group.title),
			items: group.sections
				.filter((section) => isAdmin || !section.adminOnly)
				.map((section) => ({
					id: section.id,
					to: paths.settings(section.id),
					label: translate(section.label),
				})),
		}))
		.filter((group) => group.items.length > 0);
}

/** The title a section's page and heading carry. */
export function sectionTitle(id: SettingsSectionId): string {
	return translate(`settings.section.${id}`);
}

/** What a section's page says it is for. */
export function sectionDescription(id: SettingsSectionId): string {
	return translate(`settings.section.${id}.description`);
}
