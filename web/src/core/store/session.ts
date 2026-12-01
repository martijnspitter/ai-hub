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
