import type { CommandBus } from "@/core/commands/command-bus";
import { DismissNoticeCommand, dismissNoticeHandler } from "./commands/dismiss-notice.command";

/** Wires the feature's command handlers into the bus. */
export function registerNoticesFeature(bus: CommandBus): void {
	bus.register(DismissNoticeCommand, dismissNoticeHandler);
}
