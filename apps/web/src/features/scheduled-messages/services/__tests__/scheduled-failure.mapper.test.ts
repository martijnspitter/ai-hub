import { describe, expect, it } from "vitest";
import { failureWords } from "../scheduled-failure.mapper";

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
			"scheduled_author_inactive",
			"schedule_overdue",
		]) {
			expect(failureWords({ code, message: "hub words" }, "#dev")).not.toBe("hub words");
		}
	});

	it("says it plainly when the hub gave neither a known code nor words", () => {
		expect(failureWords({ code: "", message: "" }, "#dev")).toBe("It couldn't be posted.");
	});

	it("uses the hub's own words for a code it does not know", () => {
		expect(failureWords({ code: "something_new", message: "It broke." }, "#dev")).toBe("It broke.");
	});
});
