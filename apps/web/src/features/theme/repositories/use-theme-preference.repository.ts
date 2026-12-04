import { useSelector } from "react-redux";
import { selectThemePreference } from "../store/theme.slice";
import type { ThemePreference } from "../types/theme.types";

export function useThemePreferenceRepository(): ThemePreference {
	return useSelector(selectThemePreference);
}
