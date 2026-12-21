import { defineFeature } from "@/core/di/feature";

/**
 * The workshop's specimens of Settings → Hub → Org (ADR-0035): named with its lists, people who no longer match, the
 * lists set by the server's environment, an unnamed Org with no list, a value typed wrong with the hub's refusal, and a
 * phone's width. Drawn with sample data from the live form; nothing runs here.
 */
export const orgSpecimensFeature = defineFeature({ name: "org-specimens" });
