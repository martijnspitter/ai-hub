import { useEffect } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { ActionServiceToken } from "@/core/services/action.service";
import { themePreferences } from "@/shared/design/theme-preference";
import { useThemePreferenceRepository } from "../repositories/use-theme-preference.repository";
import { ThemeServiceToken } from "../services/theme.service";
import type { ThemeOptionViewModel } from "../types/theme.types";

/** The theme picker: the choices, the current one marked, and a click runs `theme.set`. */
export function useThemePicker() {
	const service = useInjected(ThemeServiceToken);
	const actions = useInjected(ActionServiceToken);
	const current = useThemePreferenceRepository();

	useEffect(() => {
		void service.load();
	}, [service]);

	const options: ThemeOptionViewModel[] = themePreferences.map((preference) => ({
		preference,
		label: translate(`theme.${preference}`),
		selected: preference === current,
	}));
	return {
		viewModel: { options },
		handlers: {
			onSelect: (preference: string) =>
				void actions.runById("theme.set", contextOf({ preference })),
		},
	};
}
