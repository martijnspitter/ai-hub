import { createAction } from "@reduxjs/toolkit";
import type { HubBootstrap } from "../types/hub-event.types";

export type { HubBootstrap };

/**
 * The bootstrap snapshot arrived: the session is signed in. Slices seed their projections from it; the event stream
 * then resumes after its `seq`.
 */
export const bootstrapReceived = createAction<HubBootstrap>("session/bootstrapReceived");

/** There's no session (never signed in, expired or signed out). Slices drop what they projected for the last one. */
export const signedOut = createAction("session/signedOut");

/**
 * You were read again (`get_me`), after the hub said what you hold is out of date (412 `user_version_mismatch`).
 * Like the bootstrap, a snapshot that only seeds projections.
 */
export const meRefreshed = createAction<HubBootstrap["me"]>("session/meRefreshed");
