import type { CommandBus } from "@/core/commands/command-bus";
import { CommandBusToken } from "@/core/commands/command-bus";
import type { Container } from "@/core/di/container";
import { DismissNoticeCommand, dismissNoticeHandler } from "./commands/dismiss-notice.command";
import { NoticeService, NoticeServiceToken } from "./services/notice.service";

/** Wires the feature's service and command handlers into the app container and bus. */
export function registerNoticesFeature(container: Container, bus: CommandBus): void {
	container.register(NoticeServiceToken, (c) => new NoticeService(c.resolve(CommandBusToken)));
	bus.register(DismissNoticeCommand, dismissNoticeHandler);
}
