import { describe, expect, it } from "vitest";
import type { ScheduledMessage } from "../../types/scheduled-message.types";
import { inSendOrder, scheduledCountLabel, scheduledHere } from "../scheduled-order.mapper";

const at = (day: number, hour: number) => new Date(2026, 11, day, hour).toISOString();

function message(id: string, sendAt: string, overrides: Partial<ScheduledMessage> = {}) {
	return {
		id,
		spaceId: "spc_dev",
		threadId: "msg_1",
		body: "Restart the swarm",
		sendAt,
		version: 1,
		state: "pending",
		failure: null,
		...overrides,
	} satisfies ScheduledMessage;
}

describe("inSendOrder", () => {
	it("is soonest first, and the same time by id", () => {
		const later = message("sch_b", at(17, 9));
		const sooner = message("sch_c", at(16, 15));
		const tie = message("sch_a", at(17, 9));
		expect(inSendOrder([later, sooner, tie]).map((m) => m.id)).toEqual(["sch_c", "sch_a", "sch_b"]);
	});
});

describe("scheduledHere", () => {
	const reply = message("sch_1", at(17, 9));
	const other = message("sch_2", at(16, 15), { threadId: "msg_2" });
	const fresh = message("sch_3", at(18, 9), { threadId: null });
	const failed = message("sch_4", at(16, 9), {
		state: "failed",
		failure: { code: "schedule_overdue", message: "Too late" },
	});

	it("is what waits for one thread, or for the space's new threads, soonest first", () => {
		expect(scheduledHere([reply, other, fresh], "spc_dev", "msg_1")).toEqual([reply]);
		expect(scheduledHere([reply, other, fresh], "spc_dev", null)).toEqual([fresh]);
		expect(scheduledHere([reply, other, fresh], "spc_other", "msg_1")).toEqual([]);
	});

	it("leaves out one that failed: it is not waiting any more", () => {
		expect(scheduledHere([failed, reply], "spc_dev", "msg_1")).toEqual([reply]);
	});
});

describe("scheduledCountLabel", () => {
	it("says Scheduled (n)", () => {
		expect(scheduledCountLabel(2)).toBe("Scheduled (2)");
	});
});
