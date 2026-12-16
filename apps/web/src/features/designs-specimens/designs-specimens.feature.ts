import { defineFeature } from "@/core/di/feature";

/**
 * The workshop's specimens of designs (#786): the `design@1` card and the full-size view in each of their states, drawn
 * from the live views with the stand-in's sample designs. Nothing runs here.
 */
export const designsSpecimensFeature = defineFeature({ name: "designs-specimens" });
