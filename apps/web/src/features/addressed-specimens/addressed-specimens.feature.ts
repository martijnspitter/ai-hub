import { defineFeature } from "@/core/di/feature";

/**
 * The workshop's specimens of the addressed chip (#833): the shared `RemovableChip` as the composer shows it, drawn with
 * sample copy. Nothing runs here: removing a chip does nothing.
 */
export const addressedSpecimensFeature = defineFeature({ name: "addressed-specimens" });
