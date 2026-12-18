import { defineFeature } from "@/core/di/feature";

/**
 * The code of a diff (#443): a hunk's lines as rows, unified or split, highlighted when the grammar is ready, and the
 * height they take, so a stream can reserve it before drawing. Pure; nothing runs here.
 */
export const diffCodeFeature = defineFeature({ name: "diff-code" });
