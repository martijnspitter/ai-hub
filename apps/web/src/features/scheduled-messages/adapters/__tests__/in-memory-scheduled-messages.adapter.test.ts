import { describe, expect, it } from "vitest";
import { HubApiProblem } from "@/core/adapters/hub-api.adapter";
import type { ScheduleInput } from "../../types/scheduled-message.types";
import { createInMemoryScheduledMessagesAdapter } from "../in-memory-scheduled-messages.adapter";

const NOW = Date.UTC(2026, 11, 16, 10, 0);
const HOUR = 3_600_000;
const input = (sendAt: number, body = "Hello"): ScheduleInput => ({
	target: { kind: "channel", spaceId: "spc_dev", threadId: null, where: "#dev", threadTitle: "" },
	body,
	sendAt: new Date(sendAt).toISOString(),
});
const adapter = () => createInMemoryScheduledMessagesAdapter(() => NOW);

async function codeOf(attempt: Promise<unknown>): Promise<string> {
	try {
		await attempt;
	} catch (error) {
		return error instanceof HubApiProblem ? error.problem.code : "other";
	}
	return "none";
}

describe("in-memory scheduled messages adapter", () => {
	it("holds a message, lists it, and gives it an id", async () => {
		const held = adapter();
		const created = await held.schedule(input(NOW + HOUR), "key-1");
		expect(created).toMatchObject({ body: "Hello", state: "pending" });
		expect(created.id).toMatch(/^sch_/);
		expect(await held.list()).toEqual([created]);
	});

	it("keeps the hub's limits: a minute ahead, at most 30 days, 50 pending", async () => {
		const held = adapter();
		expect(await codeOf(held.schedule(input(NOW + 30_000), "k"))).toBe("schedule_too_soon");
		expect(await codeOf(held.schedule(input(NOW + 31 * 24 * HOUR), "k"))).toBe("schedule_too_far");
		for (let index = 0; index < 50; index++) {
			await held.schedule(input(NOW + HOUR), `k${index}`);
		}
		expect(await codeOf(held.schedule(input(NOW + HOUR), "k"))).toBe("schedule_limit");
	});

	it("edits the text and the time, checking the time again", async () => {
		const held = adapter();
		const { id } = await held.schedule(input(NOW + HOUR), "k");
		const later = new Date(NOW + 2 * HOUR).toISOString();
		expect(await held.edit({ id, body: "Edited", sendAt: later })).toMatchObject({
			body: "Edited",
			sendAt: later,
		});
		expect(await held.edit({ id, sendAt: later })).toMatchObject({ body: "Edited" });
		expect(await codeOf(held.edit({ id, sendAt: new Date(NOW).toISOString() }))).toBe(
			"schedule_too_soon",
		);
	});

	it("cancelling or sending now drops it, and a second try says it is gone", async () => {
		const held = adapter();
		const first = await held.schedule(input(NOW + HOUR), "k1");
		const second = await held.schedule(input(NOW + HOUR), "k2");
		await held.cancel(first.id);
		await held.sendNow(second.id);
		expect(await held.list()).toEqual([]);
		expect(await codeOf(held.cancel(first.id))).toBe("scheduled_message_not_found");
		expect(await codeOf(held.edit({ id: second.id }))).toBe("scheduled_message_not_found");
	});
});
