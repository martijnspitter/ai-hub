import { defineFeature } from "@/core/di/feature";

/**
 * The workshop's specimens of the split button (#787): the shared `SplitButton` in each state, drawn with sample copy.
 * Nothing runs here: the menu's items do nothing.
 */
export const splitButtonSpecimensFeature = defineFeature({ name: "split-button-specimens" });
