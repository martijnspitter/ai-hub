import { describe, expect, it } from "vitest";
import {
	choicesOf,
	fromInputs,
	MAX_AHEAD_MS,
	MIN_AHEAD_MS,
	quickChoices,
	relativeOf,
	sendAtOf,
	timeProblemOf,
	toDateInput,
	toTimeInput,
	whenOf,
} from "../schedule-time.mapper";

// Times are built in the machine's own zone, as the mapper reads them, so the tests hold in any time zone.
const local = (day: number, hour: number, minute = 0, month = 11) =>
	new Date(2026, month, day, hour, minute).getTime();
/** Wednesday 16 December 2026, 10:30. */
const wednesday = local(16, 10, 30);
const HOUR = 3_600_000;

describe("inputs", () => {
	it("reads a date and a time as a moment in the viewer's zone, and back", () => {
		const at = fromInputs("2026-12-18", "14:05");
		expect(at).toBe(local(18, 14, 5));
		expect(toDateInput(local(18, 14, 5))).toBe("2026-12-18");
		expect(toTimeInput(local(18, 14, 5))).toBe("14:05");
	});

	it("refuses what is incomplete or not a real time", () => {
		expect(fromInputs("", "14:05")).toBeNull();
		expect(fromInputs("2026-12-18", "")).toBeNull();
		expect(fromInputs("2026-02-30", "09:00")).toBeNull();
		expect(fromInputs("2026-12-18", "25:00")).toBeNull();
	});
});

describe("quickChoices", () => {
	it("offers in 1 hour, in 3 hours, tomorrow 09:00 and Monday 09:00", () => {
		expect(quickChoices(wednesday)).toEqual([
			{ id: "inOneHour", at: wednesday + HOUR },
			{ id: "inThreeHours", at: wednesday + 3 * HOUR },
			{ id: "tomorrow", at: local(17, 9) },
			{ id: "monday", at: local(21, 9) },
		]);
	});

	it("lands the hour choices on a whole minute, so 13:30 is sent at 13:30:00 however far into the minute it is", () => {
		const secondsIn = wednesday + 42_137;
		const at = (id: string) => quickChoices(secondsIn).find((choice) => choice.id === id)?.at;
		expect(at("inOneHour")).toBe(wednesday + HOUR);
		expect(at("inThreeHours")).toBe(wednesday + 3 * HOUR);
		expect(sendAtOf({ choice: "inThreeHours", date: "", time: "" }, secondsIn)).toBe(
			wednesday + 3 * HOUR,
		);
	});

	it("leaves Monday out when it is tomorrow (a Sunday), and means the next one on a Monday", () => {
		const sunday = local(20, 18);
		expect(quickChoices(sunday).map((choice) => choice.id)).toEqual([
			"inOneHour",
			"inThreeHours",
			"tomorrow",
		]);
		const monday = local(21, 8);
		expect(quickChoices(monday).find((choice) => choice.id === "monday")?.at).toBe(local(28, 9));
	});

	it("takes tomorrow across a month's end", () => {
		const lastDay = new Date(2026, 11, 31, 22, 0).getTime();
		expect(quickChoices(lastDay).find((choice) => choice.id === "tomorrow")?.at).toBe(
			new Date(2027, 0, 1, 9).getTime(),
		);
	});
});

describe("sendAtOf", () => {
	it("is the chosen quick choice's moment, or the typed date and time, or nothing", () => {
		const blank = { date: "", time: "" };
		expect(sendAtOf({ choice: "tomorrow", ...blank }, wednesday)).toBe(local(17, 9));
		expect(sendAtOf({ choice: "custom", date: "2026-12-18", time: "09:15" }, wednesday)).toBe(
			local(18, 9, 15),
		);
		expect(sendAtOf({ choice: "custom", date: "2026-12-18", time: "" }, wednesday)).toBeNull();
		expect(sendAtOf({ choice: null, ...blank }, wednesday)).toBeNull();
	});
});

describe("timeProblemOf", () => {
	const custom = (at: number) => ({
		choice: "custom" as const,
		date: toDateInput(at),
		time: toTimeInput(at),
	});

	it("is empty for a time a minute or more ahead and up to 30 days", () => {
		expect(timeProblemOf(custom(wednesday + MIN_AHEAD_MS), wednesday)).toBe("");
		expect(timeProblemOf(custom(wednesday + MAX_AHEAD_MS), wednesday)).toBe("");
		expect(timeProblemOf({ choice: "inOneHour", date: "", time: "" }, wednesday)).toBe("");
	});

	it("says when nothing is chosen or a date or time is missing", () => {
		expect(timeProblemOf({ choice: null, date: "", time: "" }, wednesday)).toBe(
			"Choose when it should go out.",
		);
		expect(timeProblemOf({ choice: "custom", date: "2026-12-18", time: "" }, wednesday)).toBe(
			"Pick a date and a time.",
		);
	});

	it("says when it is less than a minute ahead or in the past", () => {
		expect(timeProblemOf(custom(wednesday), wednesday)).toBe(
			"Pick a time at least 1 minute from now.",
		);
		expect(timeProblemOf(custom(wednesday - 2 * HOUR), wednesday)).toBe(
			"Pick a time at least 1 minute from now.",
		);
	});

	it("says when it is more than 30 days ahead, and until when it may be", () => {
		const problem = timeProblemOf(custom(wednesday + MAX_AHEAD_MS + 2 * HOUR), wednesday);
		expect(problem).toMatch(/^Pick a time within the next 30 days \(until .+\)\.$/);
		expect(problem).toContain("Jan 15, 2027");
	});
});

describe("whenOf", () => {
	it("says today, tomorrow, or the day, with the time", () => {
		expect(whenOf(local(16, 15, 2), wednesday)).toBe("Today at 15:02");
		expect(whenOf(local(17, 9), wednesday)).toBe("Tomorrow at 09:00");
		expect(whenOf(local(21, 9), wednesday)).toBe("Mon, Dec 21 at 09:00");
	});

	it("names the year when it is another one", () => {
		expect(whenOf(new Date(2027, 0, 4, 9).getTime(), wednesday)).toBe("Mon, Jan 4, 2027 at 09:00");
	});

	it("counts midnight as the start of tomorrow", () => {
		expect(whenOf(local(17, 0, 5), local(16, 23, 50))).toBe("Tomorrow at 00:05");
	});
});

describe("relativeOf", () => {
	it("is in minutes, hours and days", () => {
		expect(relativeOf(wednesday + 30_000, wednesday)).toBe("in under a minute");
		expect(relativeOf(wednesday + 25 * 60_000, wednesday)).toBe("in 25 min");
		expect(relativeOf(wednesday + 3 * HOUR + 10 * 60_000, wednesday)).toBe("in 3 h");
		expect(relativeOf(wednesday + 5 * 24 * HOUR, wednesday)).toBe("in 5 days");
	});
});

describe("choicesOf", () => {
	it("lists the quick choices with when each is, then At…, and marks the chosen one", () => {
		const choices = choicesOf({ choice: "tomorrow" }, wednesday);
		expect(choices.map((choice) => [choice.label, choice.when, choice.selected])).toEqual([
			["In 1 hour", "Today at 11:30", false],
			["In 3 hours", "Today at 13:30", false],
			["Tomorrow morning", "Tomorrow at 09:00", true],
			["Monday morning", "Mon, Dec 21 at 09:00", false],
			["At…", "", false],
		]);
	});
});
