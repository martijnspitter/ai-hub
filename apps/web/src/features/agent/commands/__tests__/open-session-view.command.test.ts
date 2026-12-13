import { describe, expect, it } from "vitest";
import { HubApiProblem, type Problem } from "@/core/adapters/hub-api.adapter";
import type { IAgentAdapter } from "../../adapters/agent.adapter";
import { createOpenSessionViewHandler, OpenSessionViewCommand } from "../open-session-view.command";

const command = Object.freeze({
	...OpenSessionViewCommand({ sessionId: "ses_1", runnerName: "anna-mbp" }),
	meta: { idempotencyKey: "key-1" },
});

function adapter(openSessionView: IAgentAdapter["openSessionView"]): IAgentAdapter {
	return { openSessionView } as IAgentAdapter;
}

const copied: string[] = [];
const clipboard = {
	writeText: async (text: string) => {
		copied.push(text);
		return true;
	},
};

describe("open_session_view", () => {
	it("asks the hub and dispatches nothing: the daemon's answer arrives on the stream", async () => {
		const calls: string[][] = [];
		const dispatched: unknown[] = [];
		const handler = createOpenSessionViewHandler(
			adapter(async (id, key) => {
				calls.push([id, key]);
			}),
			clipboard,
		);
		expect(await handler(command, { dispatch: (a) => dispatched.push(a) })).toBe(true);
		expect(calls).toEqual([["ses_1", "key-1"]]);
		expect(dispatched).toEqual([]);
	});

	it("falls back to copying the command on 409 runner_cannot_open_views", async () => {
		copied.length = 0;
		const dispatched: unknown[] = [];
		const handler = createOpenSessionViewHandler(
			adapter(async () => {
				throw new HubApiProblem({
					code: "runner_cannot_open_views",
					title: "No viewer",
					status: 409,
				} as Problem);
			}),
			clipboard,
		);
		expect(await handler(command, { dispatch: (a) => dispatched.push(a) })).toBe(false);
		expect(copied).toEqual(["hub session tail ses_1 --follow"]);
		expect(dispatched).toHaveLength(1);
	});

	it("lets any other problem through", async () => {
		const handler = createOpenSessionViewHandler(
			adapter(async () => {
				throw new HubApiProblem({
					code: "thread_session_not_found",
					title: "Gone",
					status: 404,
				} as Problem);
			}),
			clipboard,
		);
		await expect(handler(command, { dispatch: () => {} })).rejects.toBeInstanceOf(HubApiProblem);
	});
});
