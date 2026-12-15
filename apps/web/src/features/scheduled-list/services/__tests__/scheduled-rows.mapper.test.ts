import { describe, expect, it } from "vitest";
import type { ScheduledMessage } from "@/features/scheduled-messages";
import {
	failureWords,
	snippetOf,
	toScheduledListRows,
	toScheduledRowViewModel,
} from "../scheduled-rows.mapper";

const now = new Date(2026, 11, 16, 10, 30).getTime();
const at = (day: number, hour: number, minute = 0) =>
	new Date(2026, 11, day, hour, minute).toISOString();
const dev = { where: "#dev", threadTitle: "Retries" };

function message(
	id: string,
	sendAt: string,
	overrides: Partial<ScheduledMessage> = {},
): ScheduledMessage {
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

describe("toScheduledRowViewModel", () => {
	it("says where, what, when and how far off", () => {
		expect(toScheduledRowViewModel(message("sch_1", at(16, 15, 2)), dev, now)).toEqual({
			id: "sch_1",
			where: "#dev",
			thread: "Retries",
			snippet: "Restart the swarm",
			when: "Today at 15:02",
			datetime: at(16, 15, 2),
			relative: "in 4 h",
			state: "pending",
			failure: "",
		});
	});

	it("calls a new thread a new thread, and a reply whose thread is not known yet a thread", () => {
		const fresh = toScheduledRowViewModel(
			message("sch_2", at(17, 9), { spaceId: "dm_1", threadId: null }),
			{ where: "Bob", threadTitle: "" },
			now,
		);
		expect(fresh).toMatchObject({ where: "Bob", thread: "New thread" });
		const reply = toScheduledRowViewModel(
			message("sch_3", at(17, 9)),
			{ where: "#dev", threadTitle: "" },
			now,
		);
		expect(reply.thread).toBe("A thread");
	});

	it("is sending once it is due", () => {
		expect(toScheduledRowViewModel(message("sch_3", at(16, 10, 0)), dev, now)).toMatchObject({
			state: "sending",
			relative: "Sending…",
		});
	});

	it("says why one failed, in plain words, and has no time left to count down", () => {
		const row = toScheduledRowViewModel(
			message("sch_4", at(16, 9), {
				state: "failed",
				failure: { code: "thread_not_found", message: "thread not found" },
			}),
			dev,
			now,
		);
		expect(row).toMatchObject({
			state: "failed",
			relative: "",
			failure: "You can't see that thread any more, so there was nowhere to send it.",
		});
	});
});

describe("failureWords", () => {
	it("names where it was going for a channel that is gone", () => {
		expect(failureWords({ code: "channel_not_found", message: "x" }, "#ops")).toBe(
			"You can't write in #ops any more, so there was nowhere to send it.",
		);
	});

	it("has words for each of the hub's failure codes", () => {
		for (const code of [
			"thread_not_found",
			"conversation_not_found",
			"channel_not_found",
			"agent_loop_limit",
			"agent_budget_exceeded",
			"secret_detected",
			"schedule_overdue",
		]) {
			expect(failureWords({ code, message: "hub words" }, "#dev")).not.toBe("hub words");
		}
	});

	it("uses the hub's own words for a code it does not know", () => {
		expect(failureWords({ code: "something_new", message: "It broke." }, "#dev")).toBe("It broke.");
	});
});

describe("toScheduledListRows", () => {
	it("gives each row the context its own actions need", () => {
		const [row] = toScheduledListRows(
			[message("sch_1", at(18, 14, 5), { version: 3 })],
			{ sch_1: dev },
			"scope-1",
		);
		expect(row).toEqual({
			id: "sch_1",
			itemContexts: ["scheduled-message"],
			itemData: {
				scope: "scope-1",
				scheduledId: "sch_1",
				version: "3",
				state: "pending",
				body: "Restart the swarm",
				snippet: "Restart the swarm",
				where: "#dev",
				date: "2026-12-18",
				time: "14:05",
			},
		});
	});
});
