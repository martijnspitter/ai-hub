import { useSelector } from "react-redux";
import { selectUiPrefs, type UiPrefsRootState } from "../store/ui-prefs.slice";
import type { UiPrefs } from "../types/ui-prefs.types";

/** The spaces starred and the sections folded in this browser. */
export function useUiPrefsRepository(): UiPrefs {
	return useSelector((state: UiPrefsRootState) => selectUiPrefs(state));
}
