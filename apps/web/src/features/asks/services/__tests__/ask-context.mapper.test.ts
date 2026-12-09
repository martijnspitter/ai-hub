import { describe, expect, it } from "vitest";
import { toAskContextViewModel } from "../ask-context.mapper";

const detail = {
	context: "Two ways to migrate.",
	analyses: [
		{ option: "approve", analysis: "Runs the migration." },
		{ option: "deny", analysis: "Keeps things as they are." },
	],
	recommendation: "Approve: it is reversible.",
	noCodeReason: null,
};
const upper = (option: string) => option.toUpperCase();

describe("toAskContextViewModel", () => {
	it("has nothing for an ask that carries nothing (a person's ask)", () => {
		expect(
			toAskContextViewModel("ask_1", undefined, { expanded: false, narrow: false }, upper),
		).toBeNull();
	});

	it("keeps the options in the analyses' order, labelled as their buttons", () => {
		const vm = toAskContextViewModel("ask_1", detail, { expanded: true, narrow: true }, upper);
		expect(vm).toMatchObject({
			askId: "ask_1",
			expanded: true,
			sheet: true,
			recommendation: "Approve: it is reversible.",
			context: "Two ways to migrate.",
			options: [
				{ key: "approve", label: "APPROVE", analysis: "Runs the migration." },
				{ key: "deny", label: "DENY", analysis: "Keeps things as they are." },
			],
			noCodeReason: null,
		});
	});

	it("says why no code comes with it, as a quiet line", () => {
		const vm = toAskContextViewModel(
			"ask_1",
			{ ...detail, noCodeReason: "a naming decision" },
			{ expanded: false, narrow: false },
			upper,
		);
		expect(vm?.noCodeReason).toBe("No diagram or code: a naming decision");
		expect(vm?.sheet).toBe(false);
	});
});
