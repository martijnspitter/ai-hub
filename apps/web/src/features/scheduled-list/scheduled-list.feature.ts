import { defineFeature } from "@/core/di/feature";

/**
 * The Scheduled page (#309): your messages the hub posts later, and the ones it could not post. Its state, commands and
 * actions belong to `scheduled-messages`; this feature is the page's use case, views and mappers, apart so that it may
 * read the direct conversations' names for where a message goes without the composer and this page importing each other.
 */
export const scheduledListFeature = defineFeature({ name: "scheduled-list" });
