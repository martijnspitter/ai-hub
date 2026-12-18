import { defineFeature } from "@/core/di/feature";

/**
 * The workshop's specimens of the diff view (#443): the file tree and stream, the panel, the collapsed files and a phone,
 * drawn from the live views with the fixtures (the hub's own JSON). Nothing runs here.
 */
export const diffsSpecimensFeature = defineFeature({ name: "diffs-specimens" });
