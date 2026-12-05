import { type CommandResult, withQuietFailure } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import { GetThreadActivityCommand } from "../commands/get-thread-activity.command";
import type { ThreadActivitySnapshot } from "../types/activity.types";

export interface IActivityService {
	/** Reads what agents are doing in a thread; quietly, because the stream keeps it current after. */
	loadActivity(threadId: string): Promise<CommandResult<ThreadActivitySnapshot>>;
}

export const ActivityServiceToken = createToken<IActivityService>("ActivityService");

export class ActivityService implements IActivityService {
	readonly #bus: ICommandBus;

	constructor(bus: ICommandBus) {
		this.#bus = bus;
	}

	loadActivity(threadId: string): Promise<CommandResult<ThreadActivitySnapshot>> {
		return this.#bus.execute(withQuietFailure(GetThreadActivityCommand({ threadId })));
	}
}
