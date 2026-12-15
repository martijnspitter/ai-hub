import { describe, expect, it } from "vitest";
import { emptyScheduleDraft } from "../../types/scheduled-message.types";
import { pickerProblemOf, toSchedulePickerViewModel } from "../schedule-picker.mapper";

const now = new Date(2026, 11, 16, 10, 30).getTime();
const create = { ...emptyScheduleDraft, open: true, where: "#dev" };

describe("toSchedulePickerViewModel", () => {
	it("starts with nothing chosen and nothing said about it", () => {
		const picker = toSchedulePickerViewModel(create, now);
		expect(picker).toMatchObject({
			title: "Send later",
			description: "The hub sends it as you, to #dev, at the time you choose.",
			showBody: false,
			preview: "",
			error: "",
			submitLabel: "Schedule",
		});
		expect(picker.choices.some((choice) => choice.selected)).toBe(false);
	});

	it("says the chosen time in words", () => {
		const picker = toSchedulePickerViewModel({ ...create, choice: "tomorrow" }, now);
		expect(picker.preview).toBe("Goes out Tomorrow at 09:00.");
		expect(picker.choices.find((choice) => choice.selected)?.id).toBe("tomorrow");
		expect(picker.customSelected).toBe(false);
	});

	it("shows the date and time of At… and says a time that can never work at once", () => {
		const picker = toSchedulePickerViewModel(
			{ ...create, choice: "custom", date: "2026-12-16", time: "10:30" },
			now,
		);
		expect(picker.customSelected).toBe(true);
		expect(picker.error).toBe("Pick a time at least 1 minute from now.");
		expect(picker.preview).toBe("");
	});

	it("keeps quiet about what is missing until the button was pressed", () => {
		const draft = { ...create, choice: "custom" as const, date: "2026-12-18", time: "" };
		expect(toSchedulePickerViewModel(draft, now).error).toBe("");
		expect(toSchedulePickerViewModel({ ...draft, tried: true }, now).error).toBe(
			"Pick a date and a time.",
		);
	});

	it("puts the hub's refusal before anything else", () => {
		const picker = toSchedulePickerViewModel(
			{ ...create, choice: "tomorrow", refusal: "Cancel or send one first." },
			now,
		);
		expect(picker.error).toBe("Cancel or send one first.");
	});

	it("edits the text and the time, and refuses an empty text once tried", () => {
		const edit = {
			...create,
			mode: "edit" as const,
			scheduledId: "sch_1",
			body: "  ",
			choice: "custom" as const,
			date: "2026-12-18",
			time: "09:00",
		};
		const picker = toSchedulePickerViewModel({ ...edit, tried: true }, now);
		expect(picker).toMatchObject({
			title: "Edit scheduled message",
			showBody: true,
			bodyError: "A message needs some text.",
			submitLabel: "Save",
		});
		expect(toSchedulePickerViewModel(edit, now).bodyError).toBe("");
	});

	it("names the viewer's time zone", () => {
		expect(toSchedulePickerViewModel(create, now).zone).toMatch(
			/^Times are in your time zone, .+\.$/,
		);
	});
});

describe("pickerProblemOf", () => {
	it("is empty when there is a usable time (and, editing, a text)", () => {
		expect(pickerProblemOf({ ...create, choice: "inOneHour" }, now)).toBe("");
		expect(pickerProblemOf({ ...create, mode: "edit", body: "x", choice: "inOneHour" }, now)).toBe(
			"",
		);
	});

	it("says what is wrong first: an empty text when editing, else the time", () => {
		expect(pickerProblemOf({ ...create, mode: "edit", body: "", choice: "inOneHour" }, now)).toBe(
			"A message needs some text.",
		);
		expect(pickerProblemOf(create, now)).toBe("Choose when it should go out.");
	});
});
