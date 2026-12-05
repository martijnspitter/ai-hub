import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { AnyCommand, CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import type { IViewScopeService } from "@/core/services/view-scope.service";
import { ChangeSearchDraftCommand } from "../../commands/change-search-draft.command";
import type { SearchRequest } from "../../types/search.types";
import { SearchService, searchDebounceMs } from "../search.service";

function setup() {
	const executed: AnyCommand[] = [];
	const tracked: string[] = [];
	const bus: ICommandBus = {
		execute: async (command) => {
			executed.push(command);
			// A read that is cancelled fails like an aborted fetch does.
			const { signal } = command.payload as Partial<SearchRequest>;
			return (
				signal?.aborted
					? { ok: false, failure: { code: "x", title: "aborted" } }
					: { ok: true, value: undefined }
			) as never;
		},
	};
	const scopes: IViewScopeService = {
		track: async <T>(scope: string, name: string, request: () => Promise<CommandResult<T>>) => {
			tracked.push(`${scope}:${name}`);
			return request();
		},
		end: async () => undefined,
	};
	return { executed, tracked, service: new SearchService(bus, scopes) };
}

const payloads = (executed: AnyCommand[]) =>
	executed.map((command) => command.payload as SearchRequest);

describe("SearchService", () => {
	beforeEach(() => vi.useFakeTimers());
	afterEach(() => vi.useRealTimers());

	it("reads a page quietly, tracked by scope, as `search` or, after a cursor, `more`", async () => {
		const { executed, tracked, service } = setup();
		await service.loadResults("s1", " migration ");
		await service.loadResults("s1", "migration", "c2", 20);

		expect(tracked).toEqual(["s1:search", "s1:more"]);
		expect(executed.every((command) => command.meta.quietFailure)).toBe(true);
		expect(payloads(executed).map(({ query, after, limit }) => [query, after, limit])).toEqual([
			["migration", null, 20],
			["migration", "c2", 20],
		]);
	});

	it("waits for a pause in typing, then reads only the last query, a few hits", async () => {
		const { executed, service } = setup();
		service.loadResultsSoon("s1", "m");
		await vi.advanceTimersByTimeAsync(searchDebounceMs - 10);
		service.loadResultsSoon("s1", "mi");
		await vi.advanceTimersByTimeAsync(searchDebounceMs - 10);
		expect(executed).toEqual([]);
		await vi.advanceTimersByTimeAsync(20);

		expect(payloads(executed).map(({ query, limit }) => [query, limit])).toEqual([["mi", 5]]);
	});

	it("an empty query only cancels the wait", async () => {
		const { executed, service } = setup();
		service.loadResultsSoon("s1", "mig");
		service.loadResultsSoon("s1", "  ");
		await vi.advanceTimersByTimeAsync(searchDebounceMs * 2);
		expect(executed).toEqual([]);
	});

	it("cancels the read in flight when the next one starts, and the cancelled one settles as no failure", async () => {
		const { executed, service } = setup();
		const first = service.loadResults("s1", "a");
		const second = service.loadResults("s1", "ab");
		const [one, two] = await Promise.all([first, second]);

		const [signalOne, signalTwo] = payloads(executed).map((payload) => payload.signal);
		expect(signalOne?.aborted).toBe(true);
		expect(signalTwo?.aborted).toBe(false);
		expect(one.ok).toBe(true);
		expect(two.ok).toBe(true);
	});

	it("keeps scopes apart", async () => {
		const { executed, service } = setup();
		const first = service.loadResults("s1", "a");
		await service.loadResults("s2", "b");
		await first;
		expect(payloads(executed).map((payload) => payload.signal?.aborted)).toEqual([false, false]);
	});

	it("changes the draft with one command", async () => {
		const { executed, service } = setup();
		await service.changeDraft("s1", "a", "ab");
		expect(executed).toEqual([ChangeSearchDraftCommand({ scope: "s1", base: "a", text: "ab" })]);
	});
});
