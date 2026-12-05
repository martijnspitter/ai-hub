import { useSelector } from "react-redux";
import { useSessionRepository } from "@/features/session";
import { selectSettingsReturnTo } from "../store/settings.slice";

/** The page Settings was opened from, or null (a reload on a settings page, a link). */
export function useSettingsReturnRepository(): string | null {
	return useSelector(selectSettingsReturnTo);
}

/** Whether the signed-in person is an admin: the hub says so in `get_bootstrap` (`me.user.role`), the app never decides. */
export function useIsAdminRepository(): boolean {
	return useSessionRepository().me?.user.role === "admin";
}
