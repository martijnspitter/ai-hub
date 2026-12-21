import { createAction } from "@reduxjs/toolkit";
import type { Person } from "../types/composer.types";

// History reads seed the projections; the event stream keeps them live from there (ADR-0018).

/** `list_users` answered. */
export const peopleLoaded = createAction<readonly Person[]>("composer/peopleLoaded");
