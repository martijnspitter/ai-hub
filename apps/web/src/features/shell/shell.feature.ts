import { defineFeature } from "@/core/di/feature";
import { appActions } from "./actions/app.action";
import { clipboardActions } from "./actions/clipboard.action";
import { drawerActions } from "./actions/drawer.action";
import { linkActions } from "./actions/link.action";
import { listActions } from "./actions/list.action";
import { navigationActions } from "./actions/navigation.action";
import { sidebarActions } from "./actions/sidebar.action";

/** The feature, as `app/features.ts` lists it. */
export const shellFeature = defineFeature({
	name: "shell",
	actions: [
		...appActions,
		...navigationActions,
		...sidebarActions,
		...drawerActions,
		...clipboardActions,
		...linkActions,
		...listActions,
	],
});
