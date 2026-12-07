import type { CommandBus } from "@/core/commands/command-bus";
import { defineFeature } from "@/core/di/feature";
import { noticeActions } from "./actions/notice.action";
import { DismissNoticeCommand, dismissNoticeHandler } from "./commands/dismiss-notice.command";

/** Wires the feature's command handlers into the bus. */
function registerNoticesFeature(bus: CommandBus): void {
	bus.register(DismissNoticeCommand, dismissNoticeHandler);
}

/** The feature, as `app/features.ts` lists it. */
export const noticesFeature = defineFeature({
	name: "notices",
	actions: [...noticeActions],
	register: ({ bus }) => registerNoticesFeature(bus),
});
