import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { HubApiProblem } from "@/core/adapters/hub-api.adapter";
import { withIdempotencyKey } from "@/core/commands/command";
import { fakeScheduledMessagesAdapter } from "../../adapters/scheduled-messages.adapter.fake";
import { scheduledMessageSaved } from "../../store/scheduled-messages.slice";
import type { ScheduledMessage } from "../../types/scheduled-message.types";
import { createScheduleMessageHandler, ScheduleMessageCommand } from "../schedule-message.command";

const input = {
	target: { kind: "channel", spaceId: "spc_dev", threadId: null, where: "#dev", threadTitle: "" },
	body: "Restart the swarm",
	sendAt: "2026-12-17T08:00:00.000Z",
} as const;
const scheduled: ScheduledMessage = { id: "sch_1", ...input, state: "pending" };
const command = withIdempotencyKey(ScheduleMessageCommand(input), "key-1");

function run(schedule: (...args: unknown[]) => Promise<ScheduledMessage>) {
	const dispatched: UnknownAction[] = [];
	const result = createScheduleMessageHandler(
		fakeScheduledMessagesAdapter({ schedule: schedule as never }),
	)(command, { dispatch: (action) => dispatched.push(action) });
	return { result, dispatched };
}

describe("ScheduleMessageCommand handler", () => {
	it("is a remote command", () => {
		expect(ScheduleMessageCommand(input)).toMatchObject({
			type: "schedule_message",
			kind: "remote",
		});
	});

	it("sends the message with its idempotency key, dispatches once and resolves to the scheduled message", async () => {
		const calls: unknown[][] = [];
		const { result, dispatched } = run(async (...args) => {
			calls.push(args);
			return scheduled;
		});
		await expect(result).resolves.toEqual(scheduled);
		expect(calls).toEqual([[input, "key-1"]]);
		expect(dispatched).toEqual([scheduledMessageSaved(scheduled)]);
	});

	it("dispatches nothing when the hub refuses it", async () => {
		const problem = new HubApiProblem({
			type: "about:blank",
			title: "Secret detected",
			status: 422,
			code: "secret_detected",
		});
		const { result, dispatched } = run(() => Promise.reject(problem));
		await expect(result).rejects.toBe(problem);
		expect(dispatched).toEqual([]);
	});
});
