import { defineFeature } from "@/core/di/feature";
import { commandRunsActions } from "./actions/command-runs.action";

/**
 * A command's run in a thread (#752, ADR-0038 amendment 2, point 5): the result card on its message and the frame of a run
 * without its result yet, with Run again and Copy as Markdown. It projects nothing of its own: the card is the messages
 * projection's (channels), the runs the extensions slice's.
 */
export const commandRunsFeature = defineFeature({
	name: "command-runs",
	actions: [...commandRunsActions],
});
