import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { INotifierAdapter } from "../../adapters/notifier.adapter";
import { notificationSettingsChanged } from "../../store/notifications.slice";
import {
	createEnableNotificationsHandler,
	EnableNotificationsCommand,
} from "../enable-notifications.command";

describe("EnableNotificationsCommand handler", () => {
	it("asks the notifier, dispatches the outcome exactly once and returns it", async () => {
		const denied = { enabled: false, permission: "denied" } as const;
		const dispatched: UnknownAction[] = [];

		const result = await createEnableNotificationsHandler({
			enable: async () => denied,
		} as INotifierAdapter)(EnableNotificationsCommand(), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(result).toEqual(denied);
		expect(dispatched).toEqual([notificationSettingsChanged(denied)]);
	});
});
