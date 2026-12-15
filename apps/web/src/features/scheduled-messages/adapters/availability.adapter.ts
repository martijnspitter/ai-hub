/**
 * Whether the web offers Send later (#309). The hub's API for it is not wired yet, so the in-memory stand-in must not
 * reach people who would trust it with a message: it is on in the dev server and in the e2e build
 * (`VITE_SCHEDULED_MESSAGES=1`), as the workshop is. The wiring brief removes this, and the stand-in.
 */
export const scheduledMessagesAvailable: boolean =
	import.meta.env.DEV || Boolean(import.meta.env.VITE_SCHEDULED_MESSAGES);
