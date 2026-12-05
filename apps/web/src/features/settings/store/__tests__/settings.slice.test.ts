import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import { selectSettingsReturnTo, settingsEntered, settingsReducer } from "../settings.slice";

describe("settings slice", () => {
	it("remembers where settings was opened from, and forgets it on sign out", () => {
		const entered = settingsReducer(undefined, settingsEntered({ returnTo: "/inbox" }));
		expect(selectSettingsReturnTo({ settings: entered })).toBe("/inbox");
		expect(selectSettingsReturnTo({ settings: settingsReducer(entered, signedOut()) })).toBeNull();
	});
});
