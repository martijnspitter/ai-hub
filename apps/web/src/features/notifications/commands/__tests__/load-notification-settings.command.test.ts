import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { INotifierAdapter } from "../../adapters/notifier.adapter";
import { notificationSettingsChanged } from "../../store/notifications.slice";
import {
	createLoadNotificationSettingsHandler,
	LoadNotificationSettingsCommand,
} from "../load-notification-settings.command";

describe("LoadNotificationSettingsCommand handler", () => {
	it("dispatches the notifier's settings exactly once", async () => {
		const settings = { enabled: true, permission: "granted" } as const;
		const dispatched: UnknownAction[] = [];

		await createLoadNotificationSettingsHandler({
			settings: () => settings,
		} as INotifierAdapter)(LoadNotificationSettingsCommand(), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(dispatched).toEqual([notificationSettingsChanged(settings)]);
	});
});
