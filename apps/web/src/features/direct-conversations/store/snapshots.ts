import { createAction } from "@reduxjs/toolkit";
import type { DirectConversationSnapshot } from "../types/direct-conversation.types";

// History reads seed the projections; the event stream keeps them live from there (ADR-0018).

/** `list_direct_conversations` answered. */
export const conversationsLoaded = createAction<readonly DirectConversationSnapshot[]>(
	"chat/conversationsLoaded",
);
