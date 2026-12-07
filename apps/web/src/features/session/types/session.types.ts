import type { components } from "@/shared/api/schema.gen";

/** The signed-in person, their personal agent and who the web app acts as (`get_bootstrap` → `me`). */
export type Me = components["schemas"]["Me"];

/** A way to sign in to this hub (`list_login_providers`): `dev` in dev mode, `google` when configured. */
export type LoginProvider = components["schemas"]["LoginProvider"];

/** What the dev login screen sends (`create_dev_session`). */
export interface DevLoginInput {
	readonly email: string;
	/** Used when the person is new; empty means the hub derives it from the email. */
	readonly displayName: string;
}

/** What is typed into the Settings → Profile form; absent fields were not touched. */
export interface ProfileForm {
	readonly displayName?: string | undefined;
	/** Why the last save was refused (the hub's hint, shown at the field), or that you were read again (412). */
	readonly problem?: { readonly code: string; readonly hint: string } | null;
}
