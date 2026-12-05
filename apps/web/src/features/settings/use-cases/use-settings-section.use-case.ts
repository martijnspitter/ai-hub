import { translate } from "@/core/i18n/translate";
import { useIsAdminRepository } from "../repositories/use-settings.repository";
import {
	isSettingsSection,
	sectionAllowed,
	sectionDescription,
	sectionTitle,
} from "../services/settings.mapper";
import type { SettingsSectionId } from "../types/settings.types";

export type SettingsSectionViewModel =
	| { readonly status: "unknown"; readonly title: string; readonly description: string }
	| { readonly status: "forbidden"; readonly title: string; readonly description: string }
	| {
			readonly status: "ready";
			readonly section: SettingsSectionId;
			readonly title: string;
			readonly description: string;
	  };

/** What a settings page shows for `/settings/<tab>`: the section, or why not (no such section, or admins only). */
export function useSettingsSection(tab: string) {
	const isAdmin = useIsAdminRepository();
	let viewModel: SettingsSectionViewModel;
	if (!isSettingsSection(tab)) {
		viewModel = {
			status: "unknown",
			title: translate("settings.unknown.title"),
			description: translate("settings.unknown.description"),
		};
	} else if (!sectionAllowed(tab, isAdmin)) {
		viewModel = {
			status: "forbidden",
			title: sectionTitle(tab),
			description: translate("settings.forbidden"),
		};
	} else {
		viewModel = {
			status: "ready",
			section: tab,
			title: sectionTitle(tab),
			description: sectionDescription(tab),
		};
	}
	return { viewModel };
}
