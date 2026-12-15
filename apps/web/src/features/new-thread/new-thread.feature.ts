import { defineFeature } from "@/core/di/feature";

/**
 * The New thread form and the channel without a composer (#769). For now only their workshop specimens, for the owner to
 * pick where the form lives; the form, its action and its command come with the slices that build it.
 */
export const newThreadFeature = defineFeature({ name: "new-thread" });
