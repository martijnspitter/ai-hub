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
/**
 * The view scope of the idle state's recent threads. Not a component's `useId()`, so what was read outlives one mount of
 * the view (the search view popped and pushed again, a remount in development). Crossing the narrow/wide breakpoint no
 * longer remounts the command centre (#520: the app frame keeps one tree), so that is not what it guards any more.
 */
export const recentScope = "search/recent";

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
	/**
	 * A view of the search holds a scope that outlives it by one tick: a view that unmounts and mounts again in the same
	 * commit (the layout switch) keeps what was read, and the scope ends when no view holds it any more.
	 */
	changeScopeHold(scope: string): () => void;
}

export const SearchServiceToken = createToken<ISearchService>("SearchService");

export class SearchService implements ISearchService {
	readonly #bus: ICommandBus;
	readonly #scopes: IViewScopeService;
	readonly #reading = new Map<string, AbortController>();
	readonly #waiting = new Map<string, ReturnType<typeof setTimeout>>();
	readonly #holds = new Map<string, number>();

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

	changeScopeHold(scope: string): () => void {
		this.#holds.set(scope, (this.#holds.get(scope) ?? 0) + 1);
		let released = false;
		return () => {
			if (released) {
				return;
			}
			released = true;
			const left = (this.#holds.get(scope) ?? 1) - 1;
			this.#holds.set(scope, left);
			if (left > 0) {
				return;
			}
			setTimeout(() => {
				if ((this.#holds.get(scope) ?? 0) === 0) {
					this.#holds.delete(scope);
					this.#cancel(scope);
					void this.#scopes.end(scope);
				}
			}, 0);
		};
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
