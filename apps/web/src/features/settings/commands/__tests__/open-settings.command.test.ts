import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { settingsEntered } from "../../store/settings.slice";
import { createOpenSettingsHandler, OpenSettingsCommand } from "../open-settings.command";

function run(from: string, section: string) {
	const dispatched: UnknownAction[] = [];
	const navigated: string[] = [];
	createOpenSettingsHandler(
		(path) => navigated.push(path),
		() => from,
	)(OpenSettingsCommand({ section }), { dispatch: (action) => dispatched.push(action) });
	return { dispatched, navigated };
}

describe("OpenSettingsCommand handler", () => {
	it("remembers the page it came from, dispatches once and opens the section", () => {
		const { dispatched, navigated } = run("/channels/dev?x=1", "appearance");
		expect(dispatched).toEqual([settingsEntered({ returnTo: "/channels/dev?x=1" })]);
		expect(navigated).toEqual(["/settings/appearance"]);
	});
	it("keeps what it remembered when moving between sections", () => {
		const { dispatched, navigated } = run("/settings/profile", "notifications");
		expect(dispatched).toEqual([]);
		expect(navigated).toEqual(["/settings/notifications"]);
	});
	it("opens Profile without a section", () => {
		expect(run("/", "").navigated).toEqual(["/settings/profile"]);
	});
});
