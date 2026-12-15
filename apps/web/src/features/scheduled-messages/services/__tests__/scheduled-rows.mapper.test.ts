import { describe, expect, it } from "vitest";
import type { ScheduledMessage } from "../../types/scheduled-message.types";
import {
	inSendOrder,
	scheduledCountLabel,
	scheduledHere,
	snippetOf,
	toScheduledListRows,
	toScheduledRowViewModel,
} from "../scheduled-rows.mapper";

const now = new Date(2026, 11, 16, 10, 30).getTime();
const at = (day: number, hour: number, minute = 0) =>
	new Date(2026, 11, day, hour, minute).toISOString();

function message(
	id: string,
	sendAt: string,
	overrides: Partial<ScheduledMessage> = {},
): ScheduledMessage {
	return {
		id,
		target: {
			kind: "channel",
			spaceId: "spc_dev",
			threadId: "msg_1",
			where: "#dev",
			threadTitle: "Retries",
		},
		body: "Restart the swarm",
		sendAt,
		state: "pending",
		...overrides,
	};
}

describe("snippetOf", () => {
	it("is the first line with something on it, cut at 140 characters", () => {
		expect(snippetOf("\n  \n  Hello there \nsecond")).toBe("Hello there");
		const long = "x".repeat(200);
		expect(snippetOf(long)).toHaveLength(140);
		expect(snippetOf(long).endsWith("…")).toBe(true);
		expect(snippetOf("")).toBe("");
	});
});

describe("inSendOrder", () => {
	it("is soonest first, and the same time by id", () => {
		const later = message("sch_b", at(17, 9));
		const sooner = message("sch_c", at(16, 15));
		const tie = message("sch_a", at(17, 9));
		expect(inSendOrder([later, sooner, tie]).map((m) => m.id)).toEqual(["sch_c", "sch_a", "sch_b"]);
	});
});

describe("toScheduledRowViewModel", () => {
	it("says where, what, when and how far off", () => {
		expect(toScheduledRowViewModel(message("sch_1", at(16, 15, 2)), now)).toEqual({
			id: "sch_1",
			where: "#dev",
			thread: "Retries",
			snippet: "Restart the swarm",
			when: "Today at 15:02",
			datetime: at(16, 15, 2),
			relative: "in 4 h",
			sending: false,
		});
	});

	it("calls a new thread a new thread", () => {
		const row = toScheduledRowViewModel(
			message("sch_2", at(17, 9), {
				target: { kind: "direct", spaceId: "dm_1", threadId: null, where: "Bob", threadTitle: "" },
			}),
			now,
		);
		expect(row).toMatchObject({ where: "Bob", thread: "New thread" });
	});

	it("is sending once it is due", () => {
		const row = toScheduledRowViewModel(message("sch_3", at(16, 10, 0)), now);
		expect(row).toMatchObject({ sending: true, relative: "Sending…" });
		expect(
			toScheduledRowViewModel(message("sch_4", at(17, 9), { state: "sending" }), now).sending,
		).toBe(true);
	});
});

describe("toScheduledListRows", () => {
	it("gives each row the context its own actions need", () => {
		const [row] = toScheduledListRows([message("sch_1", at(18, 14, 5))], "scope-1");
		expect(row).toEqual({
			id: "sch_1",
			itemContexts: ["scheduled-message"],
			itemData: {
				scope: "scope-1",
				scheduledId: "sch_1",
				body: "Restart the swarm",
				where: "#dev",
				date: "2026-12-18",
				time: "14:05",
				sending: "false",
			},
		});
	});
});

describe("scheduledHere", () => {
	const reply = message("sch_1", at(17, 9));
	const other = message("sch_2", at(16, 15), {
		target: {
			kind: "channel",
			spaceId: "spc_dev",
			threadId: "msg_2",
			where: "#dev",
			threadTitle: "",
		},
	});
	const fresh = message("sch_3", at(18, 9), {
		target: { kind: "channel", spaceId: "spc_dev", threadId: null, where: "#dev", threadTitle: "" },
	});

	it("is what is scheduled for one thread, or for the space's new threads, soonest first", () => {
		expect(scheduledHere([reply, other, fresh], "spc_dev", "msg_1")).toEqual([reply]);
		expect(scheduledHere([reply, other, fresh], "spc_dev", null)).toEqual([fresh]);
		expect(scheduledHere([reply, other, fresh], "spc_other", "msg_1")).toEqual([]);
	});
});

describe("scheduledCountLabel", () => {
	it("says Scheduled (n)", () => {
		expect(scheduledCountLabel(2)).toBe("Scheduled (2)");
	});
});
