import type { CommandResult } from "@/core/commands/command";
import { withQuietFailure } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import { createToken } from "@/core/di/container";
import type { IViewScopeService } from "@/core/services/view-scope.service";
import { ReadSearchContextCommand } from "../commands/read-search-context.command";
import { SearchCommand } from "../commands/search.command";
import { cleanQuery } from "./search.mapper";

/** How long the command centre waits after the last key before it asks the hub. */
export const searchDebounceMs = 250;
/** A few hits under the command centre's own items; the search view lists more. */
export const commandCentreHits = 5;
export const pageHits = 20;

export interface ISearchService {
	/**
	 * Reads a page of the search (`search`) for a view scope and keeps its status as `search` (`more` for a further
	 * page). A newer read of the same scope cancels the one before it.
	 */
	loadResults(
		scope: string,
		query: string,
		after?: string | null,
		limit?: number,
	): Promise<CommandResult<void>>;
	/**
	 * The command centre's read: waits for a pause in typing, then reads like `loadResults`. Each call cancels the wait
	 * and the read before it, so an empty query only cancels.
	 */
	loadResultsSoon(scope: string, query: string, limit?: number): void;
	/**
	 * Reads the messages around a hit for the detail pane and keeps its status as `context`. A newer read of the same
	 * scope cancels the one before it.
	 */
	loadContext(scope: string, threadId: string, messageId: string): Promise<CommandResult<void>>;
}

export const SearchServiceToken = createToken<ISearchService>("SearchService");

export class SearchService implements ISearchService {
	readonly #bus: ICommandBus;
	readonly #scopes: IViewScopeService;
	readonly #reading = new Map<string, AbortController>();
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
		this.#reading.get(scope)?.abort();
		this.#reading.delete(scope);
	}

	loadResults(
		scope: string,
		query: string,
		after: string | null = null,
		limit: number = pageHits,
	): Promise<CommandResult<void>> {
		this.#cancel(scope);
		const controller = new AbortController();
		this.#reading.set(scope, controller);
		return this.#scopes.track(scope, after === null ? "search" : "more", async () => {
			// The caller shows its own failure, so no notice; and a read that a newer one cancelled failed at nothing.
			const result = await this.#bus.execute(
				withQuietFailure(
					SearchCommand({
						scope,
						query: cleanQuery(query),
						after,
						limit,
						signal: controller.signal,
					}),
				),
			);
			return controller.signal.aborted ? { ok: true, value: undefined } : result;
		});
	}

	loadResultsSoon(scope: string, query: string, limit: number = commandCentreHits): void {
		this.#cancel(scope);
		if (cleanQuery(query) === "") {
			return;
		}
		this.#waiting.set(
			scope,
			setTimeout(() => {
				this.#waiting.delete(scope);
				void this.loadResults(scope, query, null, limit);
			}, searchDebounceMs),
		);
	}

	loadContext(scope: string, threadId: string, messageId: string): Promise<CommandResult<void>> {
		const key = `${scope}/context`;
		this.#reading.get(key)?.abort();
		const controller = new AbortController();
		this.#reading.set(key, controller);
		return this.#scopes.track(scope, "context", async () => {
			const result = await this.#bus.execute(
				withQuietFailure(
					ReadSearchContextCommand({ scope, threadId, messageId, signal: controller.signal }),
				),
			);
			return controller.signal.aborted ? { ok: true, value: undefined } : result;
		});
	}
}
