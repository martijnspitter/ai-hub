import { useSelector } from "react-redux";
import { type SidebarRootState, selectSidebarPrefs } from "../store/sidebar.slice";
import type { SidebarPrefs } from "../types/sidebar.types";

/** The spaces starred and the sections folded in this browser. */
export function useSidebarPrefsRepository(): SidebarPrefs {
	return useSelector((state: SidebarRootState) => selectSidebarPrefs(state));
}
