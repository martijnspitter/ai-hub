import { type CommandResult, withQuietFailure } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import type { IViewScopeService } from "@/core/services/view-scope.service";
import { ChangeActivityLimitCommand } from "../commands/change-activity-limit.command";
import { GetThreadOverviewCommand } from "../commands/get-thread-overview.command";
import type { ThreadOverview } from "../types/overview.types";

/** How long the panel waits after an event before it reads again: a burst of events is one read. */
export const overviewDebounceMs = 400;

export interface IThreadOverviewService {
	/** Reads where a thread stands; quietly, the panel shows its own state when it fails. Its status is `overview`. */
	loadOverview(
		scope: string,
		threadId: string,
		activityLimit: number,
	): Promise<CommandResult<ThreadOverview>>;
	/** Reads again after a pause; each call cancels the wait before it. */
	loadOverviewSoon(scope: string, threadId: string, activityLimit: number): void;
	/** Asks for more (or fewer) activity entries of a thread. */
	changeActivityLimit(threadId: string, limit: number): Promise<CommandResult<void>>;
}

export const ThreadOverviewServiceToken =
	createToken<IThreadOverviewService>("ThreadOverviewService");

export class ThreadOverviewService implements IThreadOverviewService {
	readonly #bus: ICommandBus;
	readonly #scopes: IViewScopeService;
	readonly #waiting = new Map<string, ReturnType<typeof setTimeout>>();

	constructor(bus: ICommandBus, scopes: IViewScopeService) {
		this.#bus = bus;
		this.#scopes = scopes;
	}

	#cancel(scope: string): void {
		const timer = this.#waiting.get(scope);
		if (timer !== undefined) {
			clearTimeout(timer);
			this.#waiting.delete(scope);
		}
	}

	loadOverview(scope: string, threadId: string, activityLimit: number) {
		this.#cancel(scope);
		return this.#scopes.track(scope, "overview", () =>
			this.#bus.execute(withQuietFailure(GetThreadOverviewCommand({ threadId, activityLimit }))),
		);
	}

	loadOverviewSoon(scope: string, threadId: string, activityLimit: number): void {
		this.#cancel(scope);
		this.#waiting.set(
			scope,
			setTimeout(() => {
				this.#waiting.delete(scope);
				void this.loadOverview(scope, threadId, activityLimit);
			}, overviewDebounceMs),
		);
	}

	changeActivityLimit(threadId: string, limit: number) {
		return this.#bus.execute(ChangeActivityLimitCommand({ threadId, limit }));
	}
}
