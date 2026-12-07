import { translate } from "@/core/i18n/translate";
import type { Me, ProfileForm } from "../types/session.types";

/** The name field's value: what was typed, else your name. */
export function displayNameOf(me: Me, form: ProfileForm | null): string {
	return form?.displayName ?? me.user.display_name;
}

/** The name to save, or null when it is empty or already yours. */
export function nameToSave(me: Me, form: ProfileForm | null): string | null {
	const typed = displayNameOf(me, form).trim();
	return typed === "" || typed === me.user.display_name ? null : typed;
}

/** What `session.setName` needs as the action context's data (strings only): the name and the version it replaces. */
export function toSetNameContext(name: string, me: Me): Record<string, string> {
	return { displayName: name, version: String(me.user.version ?? 1) };
}

/** What a refused save says at the field: the hub's hint, or ours for a stale version (the profile was read again). */
export function problemOf(code: string, hint: string | undefined, title: string) {
	return code === "user_version_mismatch"
		? { code, hint: translate("session.profile.reloaded") }
		: { code, hint: hint ?? title };
}
