/**
 * Whether the web offers designs (#786). The hub's API for artifacts is not wired yet, so the in-memory stand-in must
 * not show in a build people use: it is on in the dev server and in the e2e build (`VITE_DESIGNS=1`), as the workshop
 * is. The wiring brief removes this, and the stand-in.
 */
export const designsAvailable: boolean =
	import.meta.env.DEV || Boolean(import.meta.env.VITE_DESIGNS);
