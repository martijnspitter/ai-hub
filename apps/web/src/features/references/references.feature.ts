import { defineFeature } from "@/core/di/feature";

/** The feature, as `app/features.ts` lists it. It only maps and draws (mappers, view, copy): nothing to register. */
export const referencesFeature = defineFeature({ name: "references" });
