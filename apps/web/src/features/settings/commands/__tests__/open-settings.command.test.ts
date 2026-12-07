import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { settingsEntered } from "../../store/settings.slice";
import {
	createOpenSettingsHandler,
	OpenSettingsCommand,
	settingsPathOf,
} from "../open-settings.command";

function run(from: string, section: string) {
	const dispatched: UnknownAction[] = [];
	createOpenSettingsHandler(() => from)(OpenSettingsCommand({ section }), {
		dispatch: (action) => dispatched.push(action),
	});
	return { dispatched, opens: settingsPathOf(section) };
}

describe("OpenSettingsCommand handler", () => {
	it("remembers the page it came from, dispatches once and opens the section", () => {
		const { dispatched, opens } = run("/channels/dev?x=1", "appearance");
		expect(dispatched).toEqual([settingsEntered({ returnTo: "/channels/dev?x=1" })]);
		expect(opens).toBe("/settings/appearance");
	});
	it("keeps what it remembered when moving between sections", () => {
		const { dispatched, opens } = run("/settings/profile", "notifications");
		expect(dispatched).toEqual([]);
		expect(opens).toBe("/settings/notifications");
	});
	it("opens Profile without a section", () => {
		expect(run("/", "").opens).toBe("/settings/profile");
	});
});
