import { createAction } from "@reduxjs/toolkit";
import type { DirectConversationSnapshot, Person } from "../types/chat.types";

// History reads seed the projections; the event stream keeps them live from there (ADR-0018).

/** `list_direct_conversations` answered. */
export const conversationsLoaded = createAction<readonly DirectConversationSnapshot[]>(
	"chat/conversationsLoaded",
);

/** `list_users` answered. */
export const peopleLoaded = createAction<readonly Person[]>("chat/peopleLoaded");
