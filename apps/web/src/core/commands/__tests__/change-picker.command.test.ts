import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { pickerChanged } from "@/core/store/picker.slice";
import { ChangePickerCommand, changePickerHandler } from "../change-picker.command";

describe("ChangePickerCommand handler", () => {
	it("dispatches pickerChanged exactly once", async () => {
		const dispatched: UnknownAction[] = [];

		await changePickerHandler(ChangePickerCommand({ picker: "channels" }), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([pickerChanged("channels")]);
	});
});
