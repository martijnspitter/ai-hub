import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { AnyCommand, CommandResult } from "@/core/commands/command";
import type { ICommandBus } from "@/core/commands/command-bus";
import type { IViewScopeService } from "@/core/services/view-scope.service";
import { overviewDebounceMs, ThreadOverviewService } from "../thread-overview.service";

function setup() {
	const executed: AnyCommand[] = [];
	const tracked: string[] = [];
	const bus: ICommandBus = {
		execute: async (command) => {
			executed.push(command);
			return { ok: true, value: undefined } as never;
		},
	};
	const scopes: IViewScopeService = {
		track: async <T>(scope: string, name: string, request: () => Promise<CommandResult<T>>) => {
			tracked.push(`${scope}:${name}`);
			return request();
		},
		end: async () => undefined,
	};
	return { executed, tracked, service: new ThreadOverviewService(bus, scopes) };
}

describe("ThreadOverviewService", () => {
	beforeEach(() => vi.useFakeTimers());
	afterEach(() => vi.useRealTimers());

	it("reads the overview quietly, tracked as `overview`, with the activity limit", async () => {
		const { executed, tracked, service } = setup();
		await service.loadOverview("s1", "msg_1", 40);

		expect(tracked).toEqual(["s1:overview"]);
		expect(executed[0]).toMatchObject({
			type: "get_thread_overview",
			payload: { threadId: "msg_1", activityLimit: 40 },
			meta: { quietFailure: true },
		});
	});

	it("reads again once after a burst of events", async () => {
		const { executed, service } = setup();
		service.loadOverviewSoon("s1", "msg_1", 20);
		await vi.advanceTimersByTimeAsync(overviewDebounceMs - 10);
		service.loadOverviewSoon("s1", "msg_1", 20);
		await vi.advanceTimersByTimeAsync(overviewDebounceMs - 10);
		expect(executed).toEqual([]);

		await vi.advanceTimersByTimeAsync(20);
		expect(executed).toHaveLength(1);
	});

	it("a read now cancels the wait for a later one", async () => {
		const { executed, service } = setup();
		service.loadOverviewSoon("s1", "msg_1", 20);
		await service.loadOverview("s1", "msg_1", 40);
		await vi.advanceTimersByTimeAsync(overviewDebounceMs * 2);

		expect(executed.map((command) => command.payload)).toEqual([
			{ threadId: "msg_1", activityLimit: 40 },
		]);
	});

	it("changes the activity limit with a local command", async () => {
		const { executed, service } = setup();
		await service.changeActivityLimit("msg_1", 40);
		expect(executed[0]).toMatchObject({
			type: "change_activity_limit",
			payload: { threadId: "msg_1", limit: 40 },
		});
	});
});
