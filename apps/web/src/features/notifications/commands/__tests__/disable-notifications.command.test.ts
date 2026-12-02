import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { INotifierAdapter } from "../../adapters/notifier.adapter";
import { notificationSettingsChanged } from "../../store/notifications.slice";
import {
	createDisableNotificationsHandler,
	DisableNotificationsCommand,
} from "../disable-notifications.command";

describe("DisableNotificationsCommand handler", () => {
	it("opts out and dispatches the settings exactly once", async () => {
		const off = { enabled: false, permission: "granted" } as const;
		const dispatched: UnknownAction[] = [];

		await createDisableNotificationsHandler({ disable: () => off } as INotifierAdapter)(
			DisableNotificationsCommand(),
			{ dispatch: (action) => dispatched.push(action) },
		);

		expect(dispatched).toEqual([notificationSettingsChanged(off)]);
	});
});
