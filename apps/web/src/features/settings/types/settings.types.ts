/** The places inside Settings (#283). Each is a route, `/settings/<id>`, and an action with a `g` chord. */
export const settingsSectionIds = [
	"profile",
	"appearance",
	"notifications",
	"agent",
	"repos",
	"commands",
	"org",
	"connections",
	"members",
	"about",
	"audit",
] as const;
export type SettingsSectionId = (typeof settingsSectionIds)[number];

/** A row of the settings sidebar. */
interface SettingsNavItemViewModel {
	readonly id: SettingsSectionId;
	readonly to: string;
	readonly label: string;
}

/** A group of rows of the settings sidebar ("Account", "My agent", "Hub"). */
export interface SettingsNavGroupViewModel {
	readonly id: string;
	readonly title: string;
	readonly items: readonly SettingsNavItemViewModel[];
}
