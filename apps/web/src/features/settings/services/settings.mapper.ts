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
}

interface GroupDefinition {
	readonly id: string;
	readonly title: TranslationKey;
	/** Only for admins: the hub decides who is one (`me.user.role`), the client only hides what isn't theirs. */
	readonly adminOnly: boolean;
	readonly sections: readonly SectionDefinition[];
}

const groups: readonly GroupDefinition[] = [
	{
		id: "account",
		title: "settings.group.account",
		adminOnly: false,
		sections: [
			{ id: "profile", label: "settings.section.profile" },
			{ id: "appearance", label: "settings.section.appearance" },
			{ id: "notifications", label: "settings.section.notifications" },
		],
	},
	{
		id: "agent",
		title: "settings.group.agent",
		adminOnly: false,
		sections: [{ id: "agent", label: "settings.section.agent" }],
	},
	{
		id: "hub",
		title: "settings.group.hub",
		adminOnly: true,
		sections: [
			{ id: "about", label: "settings.section.about" },
			{ id: "audit", label: "settings.section.audit" },
		],
	},
];

const adminOnlySections: ReadonlySet<SettingsSectionId> = new Set(
	groups.filter((group) => group.adminOnly).flatMap((group) => group.sections.map((s) => s.id)),
);

/** Whether `id` names a section of Settings. */
export function isSettingsSection(id: string): id is SettingsSectionId {
	return (settingsSectionIds as readonly string[]).includes(id);
}

/** Whether a person with this role may see the section's contents. */
export function sectionAllowed(id: SettingsSectionId, isAdmin: boolean): boolean {
	return isAdmin || !adminOnlySections.has(id);
}

/** The settings sidebar: groups of sections, without the groups a member may not see. */
export function toSettingsNav(isAdmin: boolean): SettingsNavGroupViewModel[] {
	return groups
		.filter((group) => isAdmin || !group.adminOnly)
		.map((group) => ({
			id: group.id,
			title: translate(group.title),
			items: group.sections.map((section) => ({
				id: section.id,
				to: paths.settings(section.id),
				label: translate(section.label),
			})),
		}));
}

/** The title a section's page and heading carry. */
export function sectionTitle(id: SettingsSectionId): string {
	return translate(`settings.section.${id}`);
}

/** What a section's page says it is for. */
export function sectionDescription(id: SettingsSectionId): string {
	return translate(`settings.section.${id}.description`);
}
