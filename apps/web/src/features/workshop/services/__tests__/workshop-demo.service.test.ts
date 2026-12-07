import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { CommandResult } from "@/core/commands/command";
import type { IViewScopeService } from "@/core/services/view-scope.service";
import { demoDebounceMs, demoLatencyMs, WorkshopDemoService } from "../workshop-demo.service";

function setup() {
	const tracked: string[] = [];
	const scopes: IViewScopeService = {
		track: async <T>(scope: string, name: string, request: () => Promise<CommandResult<T>>) => {
			tracked.push(`${scope}:${name}`);
			return request();
		},
		end: async () => undefined,
	};
	return { tracked, service: new WorkshopDemoService(scopes) };
}

describe("WorkshopDemoService", () => {
	beforeEach(() => vi.useFakeTimers());
	afterEach(() => vi.useRealTimers());

	it("answers once, after a pause in typing, tracked as `demo`", async () => {
		const { tracked, service } = setup();
		service.loadItemsSoon("s1", "a");
		await vi.advanceTimersByTimeAsync(demoDebounceMs - 10);
		service.loadItemsSoon("s1", "ab");
		await vi.advanceTimersByTimeAsync(demoDebounceMs - 10);
		expect(tracked).toEqual([]);
		await vi.advanceTimersByTimeAsync(20);
		expect(tracked).toEqual(["s1:demo"]);
		await vi.advanceTimersByTimeAsync(demoLatencyMs);
	});

	it("an empty query only cancels the wait", async () => {
		const { tracked, service } = setup();
		service.loadItemsSoon("s1", "a");
		service.loadItemsSoon("s1", " ");
		await vi.advanceTimersByTimeAsync(demoDebounceMs * 2);
		expect(tracked).toEqual([]);
	});
});
