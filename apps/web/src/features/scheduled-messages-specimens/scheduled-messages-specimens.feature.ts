import { defineFeature } from "@/core/di/feature";

/**
 * The workshop's specimens of Send later (#309): the time picker and the Scheduled list in each of their states, drawn
 * with sample data from the live views. Nothing runs here.
 */
export const scheduledMessagesSpecimensFeature = defineFeature({
	name: "scheduled-messages-specimens",
});
