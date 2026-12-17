import { defineFeature } from "@/core/di/feature";

/**
 * The workshop's specimens of a machine's row (#813): online with every check passing, offline, an outdated version with
 * its fix, a failing check with its detail and fix, no machine, and a phone's width. Drawn with sample data from the
 * live views; nothing runs here.
 */
export const machinesSpecimensFeature = defineFeature({ name: "machines-specimens" });
