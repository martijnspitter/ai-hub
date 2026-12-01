import type { components } from "@/shared/api/schema.gen";

/** The signed-in person, their personal agent and who the web app acts as (`get_bootstrap` → `me`). */
export type Me = components["schemas"]["Me"];

/** What the dev login screen sends (`create_dev_session`). */
export interface DevLoginInput {
	readonly email: string;
	/** Used when the person is new; empty means the hub derives it from the email. */
	readonly displayName: string;
}
