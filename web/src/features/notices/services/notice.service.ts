import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { DismissNoticeCommand } from "../commands/dismiss-notice.command";

export interface INoticeService {
	dismiss(noticeId: string): Promise<void>;
}

export const NoticeServiceToken = createToken<INoticeService>("NoticeService");

export class NoticeService implements INoticeService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	async dismiss(noticeId: string): Promise<void> {
		await this.#bus.execute(DismissNoticeCommand({ noticeId }));
	}
}
