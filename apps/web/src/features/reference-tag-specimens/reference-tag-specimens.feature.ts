import { defineFeature } from "@/core/di/feature";

/**
 * The workshop's specimens of the reference tag (#729): a pull request, an issue and a Linear issue in a message and in
 * the Overview, in every state, drawn with sample data from the live component. Nothing runs here.
 */
export const referenceTagSpecimensFeature = defineFeature({
	name: "reference-tag-specimens",
});
