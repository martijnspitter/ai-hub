/**
 * Whether the web offers the diff view (#443). The hub's API for diff artifacts is not wired yet, so the in-memory
 * stand-in must not reach people who would take its fixtures for their diffs: it is on in the dev server and in the e2e
 * build (`VITE_DIFFS=1`), as the workshop is. The wiring brief removes this, and the stand-in.
 */
export const diffsAvailable: boolean = import.meta.env.DEV || Boolean(import.meta.env.VITE_DIFFS);
