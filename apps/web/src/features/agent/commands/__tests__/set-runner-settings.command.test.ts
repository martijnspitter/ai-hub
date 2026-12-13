import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import {
	createSetRunnerSettingsHandler,
	SetRunnerSettingsCommand,
} from "../set-runner-settings.command";

describe("SetRunnerSettingsCommand handler", () => {
	it("is the remote set_runner_settings command", () => {
		expect(SetRunnerSettingsCommand({ runnerId: "run_1", keepAwake: true })).toMatchObject({
			type: "set_runner_settings",
			kind: "remote",
		});
	});

	it("sets the setting and dispatches nothing: the event stream shows it", async () => {
		const calls: [string, boolean, string][] = [];
		const dispatched: unknown[] = [];
		const handler = createSetRunnerSettingsHandler({
			getAgentPresence: () => Promise.reject(new Error("unused")),
			listRunners: async () => [],
			listThreadSessions: async () => [],
			listWakeGrants: async () => [],
			revokeWakeGrant: async () => {},
			openSessionView: async () => {},
			setRunnerKeepAwake: async (id, on, key) => {
				calls.push([id, on, key]);
			},
		});
		await handler(
			withIdempotencyKey(SetRunnerSettingsCommand({ runnerId: "run_1", keepAwake: true }), "k1"),
			{
				dispatch: (a) => dispatched.push(a),
			},
		);
		expect(calls).toEqual([["run_1", true, "k1"]]);
		expect(dispatched).toEqual([]);
	});
});
