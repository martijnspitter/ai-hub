import { describe, expect, it } from "vitest";
import type { PushState } from "../../types/notifications.types";
import { toPushStatus } from "../push-status.mapper";

const base: PushState = {
	loaded: true,
	enabled: true,
	publicKey: "BKey",
	supported: true,
	permission: "default",
	subscriptionId: null,
};

describe("toPushStatus", () => {
	it("is hidden until the config is read and whenever the hub sends no push", () => {
		expect(toPushStatus({ ...base, loaded: false })).toBe("hidden");
		expect(toPushStatus({ ...base, enabled: false })).toBe("hidden");
		expect(toPushStatus({ ...base, enabled: false, supported: false })).toBe("hidden");
	});

	it("says so when this browser can't receive pushes", () => {
		expect(toPushStatus({ ...base, supported: false, permission: "unsupported" })).toBe(
			"unsupported",
		);
	});

	it("is on with a subscription, blocked when permission was denied, off otherwise", () => {
		expect(toPushStatus({ ...base, permission: "granted", subscriptionId: "psh_1" })).toBe("on");
		expect(toPushStatus({ ...base, permission: "denied" })).toBe("blocked");
		expect(toPushStatus(base)).toBe("off");
		expect(toPushStatus({ ...base, permission: "granted" })).toBe("off");
	});
});
