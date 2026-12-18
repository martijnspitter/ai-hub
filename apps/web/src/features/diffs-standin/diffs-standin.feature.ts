import { defineFeature } from "@/core/di/feature";
import { DiffsAdapterToken, diffsAvailable } from "@/features/diffs";
import { createInMemoryDiffsAdapter } from "./adapters/in-memory-diffs.adapter";

/**
 * The stand-in for the hub's artifact API for kind `diff` (#443): it serves the fixture diffs (small, 30 files with
 * collapsed ones, a rename, a binary) so the view works before the server does. Only where `diffsAvailable`: the dev
 * server and the e2e build. Registered before the diffs feature, which reads through the adapter it binds. The wiring brief
 * deletes this feature and binds a real adapter in `diffs`.
 */
export const diffsStandinFeature = defineFeature({
	name: "diffs-standin",
	register: ({ container }) => {
		if (diffsAvailable) {
			container.register(DiffsAdapterToken, () => createInMemoryDiffsAdapter());
		}
	},
});
