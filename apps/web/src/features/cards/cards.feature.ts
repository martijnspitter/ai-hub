import { defineFeature } from "@/core/di/feature";

/** The feature, as `app/features.ts` lists it. It only draws (views, mapper, copy): nothing to register. */
export const cardsFeature = defineFeature({ name: "cards" });
