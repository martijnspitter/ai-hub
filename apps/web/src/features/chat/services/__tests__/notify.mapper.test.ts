import { describe, expect, it } from "vitest";
import { toNotifyViewModel } from "../notify.mapper";

describe("toNotifyViewModel", () => {
	it("offers to mute and follow a thread that is normal", () => {
		const menu = toNotifyViewModel(undefined, "this thread", { mute: "m", follow: "f" });

		expect(menu.mode).toBe("normal");
		expect(menu.muteLabel).toBe("Mute this thread");
		expect(menu.followLabel).toBe("Follow this thread");
		expect(menu.muteKeys).toEqual(["M"]);
		expect(menu.followKeys).toEqual(["F"]);
		expect(menu.triggerLabel).toBe("Notifications for this thread: normal");
	});

	it("offers to undo a mute, and to undo following", () => {
		expect(toNotifyViewModel("muted", "#dev", null).muteLabel).toBe("Unmute #dev");
		expect(toNotifyViewModel("muted", "#dev", null).followLabel).toBe("Follow #dev");
		expect(toNotifyViewModel("following", "#dev", null).followLabel).toBe("Unfollow #dev");
		expect(toNotifyViewModel("following", "#dev", null).muteKeys).toEqual([]);
	});
});
