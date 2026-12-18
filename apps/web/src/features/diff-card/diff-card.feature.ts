import { defineFeature } from "@/core/di/feature";

/**
 * The `diff@1` card (#443, ADR-0036): a thread's summary of a diff (its first files, counts and base) and the button that
 * opens it in the panel beside the thread, or full width on a phone. The hunks are never in the card.
 */
export const diffCardFeature = defineFeature({ name: "diff-card" });
