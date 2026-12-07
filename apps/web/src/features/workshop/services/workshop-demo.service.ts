import type { CommandResult } from "@/core/commands/command";
import { createToken } from "@/core/di/container";
import type { IViewScopeService } from "@/core/services/view-scope.service";

/** How long the demo's "server" takes to answer, after the pause in typing: long enough to see the loading state. */
export const demoDebounceMs = 250;
export const demoLatencyMs = 600;

export interface IWorkshopDemoService {
	/**
	 * Reads the demo's server items for `query` like a feature's own source does: waits for a pause in typing, then
	 * "answers" after a delay, tracked in the view scope as `demo`. Each call cancels the one before it; an empty query
	 * only cancels.
	 */
	loadItemsSoon(scope: string, query: string): void;
}

export const WorkshopDemoServiceToken = createToken<IWorkshopDemoService>("WorkshopDemoService");

/** The fake server behind the workshop's command view with server-side items. */
export class WorkshopDemoService implements IWorkshopDemoService {
	readonly #scopes: IViewScopeService;
	readonly #timers = new Map<string, ReturnType<typeof setTimeout>>();

	constructor(scopes: IViewScopeService) {
		this.#scopes = scopes;
	}

	loadItemsSoon(scope: string, query: string): void {
		clearTimeout(this.#timers.get(scope));
		this.#timers.delete(scope);
		if (query.trim() === "") {
			return;
		}
		this.#timers.set(
			scope,
			setTimeout(() => {
				this.#timers.delete(scope);
				void this.#answer(scope);
			}, demoDebounceMs),
		);
	}

	#answer(scope: string): Promise<CommandResult<void>> {
		return this.#scopes.track(
			scope,
			"demo",
			() =>
				new Promise((resolve) =>
					setTimeout(() => resolve({ ok: true, value: undefined }), demoLatencyMs),
				),
		);
	}
}
